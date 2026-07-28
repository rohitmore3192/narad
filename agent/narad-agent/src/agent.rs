use anyhow::Result;
use narad_proto::agent_service_client::AgentServiceClient;
use narad_proto::{Heartbeat, RegisterAgentRequest, TunnelRequest};
use tokio::time::{interval, Duration};
use tokio_stream::StreamExt;
use tonic::transport::{Certificate, Channel, ClientTlsConfig, Identity};
use tracing::{error, info, warn};

use crate::config::Config;
use crate::metrics::MetricsCollector;
use crate::pm2::Pm2Manager;
use crate::wireguard::{WireGuardConfig, WireGuardManager};
use crate::proxy::LocalProxy;

pub struct Agent {
    config: Config,
    metrics: MetricsCollector,
    pm2: Pm2Manager,
    wg: WireGuardManager,
    proxy: Option<LocalProxy>,
    client: Option<AgentServiceClient<Channel>>,
    session_token: Option<String>,
}

impl Agent {
    pub async fn new(config: Config) -> Result<Self> {
        let pm2 = Pm2Manager::new();
        if pm2.is_available() {
            let procs = pm2.list_processes();
            info!("PM2 detected — {} processes found", procs.len());
        }

        let wg = WireGuardManager::new("narad0");
        if WireGuardManager::is_available() {
            info!("WireGuard available on this system");
        } else {
            warn!("WireGuard (wg) not found — tunnel connectivity disabled");
        }

        let proxy = Some(LocalProxy::new("0.0.0.0:9000"));

        Ok(Self {
            config,
            metrics: MetricsCollector::new(),
            pm2,
            wg,
            proxy,
            client: None,
            session_token: None,
        })
    }

    fn build_tls_config(&self) -> Result<ClientTlsConfig> {
        let ca_pem = std::fs::read_to_string(&self.config.tls.ca_file)?;
        let cert_pem = std::fs::read_to_string(&self.config.tls.cert_file)?;
        let key_pem = std::fs::read_to_string(&self.config.tls.key_file)?;

        let ca = Certificate::from_pem(ca_pem);
        let identity = Identity::from_pem(&cert_pem, &key_pem);

        Ok(ClientTlsConfig::new()
            .ca_certificate(ca)
            .identity(identity)
            .domain_name("ncc.narad.local"))
    }

    async fn build_channel(&self) -> Result<Channel> {
        let url = self.config.control_center.url.clone();

        if self.config.tls.ca_file.is_empty() {
            warn!("TLS not configured — connecting via plaintext (INSECURE — production requires TLS)");
            let channel = tonic::transport::Endpoint::from_shared(url)?
                .connect()
                .await?;
            return Ok(channel);
        }

        let tls = self.build_tls_config()?;
        let channel = tonic::transport::Endpoint::from_shared(url)?
            .tls_config(tls)?
            .connect()
            .await?;

        info!("mTLS channel established to NCC");
        Ok(channel)
    }

    pub async fn run(&mut self) -> Result<()> {
        info!(
            "Agent {} starting, connecting to NCC at {}",
            self.config.agent.name, self.config.control_center.url
        );

        let channel = self.build_channel().await?;
        let mut client = AgentServiceClient::new(channel);

        let metrics = self.metrics.collect();
        let request = RegisterAgentRequest {
            agent_id: self.config.agent.id.clone(),
            hostname: self.config.agent.name.clone(),
            os_type: std::env::consts::OS.to_string(),
            os_version: String::new(),
            agent_version: env!("CARGO_PKG_VERSION").to_string(),
            cpu_model: String::new(),
            cpu_cores: num_cpus::get() as i32,
            ram_total_bytes: (metrics.ram_total_gb * 1_073_741_824.0) as i64,
            disk_total_bytes: (metrics.disk_total_gb * 1_073_741_824.0) as i64,
            ip_addresses: vec![],
        };

        let response = client.register_agent(request).await?;
        let resp = response.into_inner();
        self.session_token = Some(resp.session_token.clone());

        info!(
            "Agent registered successfully. Server ID: {}, Session: {}",
            resp.server_id,
            &resp.session_token[..16.min(resp.session_token.len())]
        );

        self.client = Some(client);

        if let Some(ref proxy) = self.proxy {
            if let Err(e) = proxy.start().await {
                warn!("Local proxy failed to start: {}", e);
            } else {
                info!("Local proxy started on :9000 — apps connect via localhost:9000/{{service-name}}");
            }
        }

        // Auto-setup WireGuard tunnel if available
        if WireGuardManager::is_available() {
            info!("WireGuard detected — setting up tunnel...");
            self.setup_wireguard().await;
        }

        self.heartbeat_loop().await?;

        Ok(())
    }

    async fn heartbeat_loop(&mut self) -> Result<()> {
        let mut ticker = interval(Duration::from_millis(250));
        let mut client = self.client.clone().expect("client not initialized");

        info!("Heartbeat loop started (250ms interval, persistent bidirectional stream)");

        let mut stream = None;
        let mut stream_alive = false;

        loop {
            ticker.tick().await;
            let metrics = self.metrics.collect();

            if !stream_alive {
                let hb = Heartbeat {
                    agent_id: self.config.agent.id.clone(),
                    status: "healthy".to_string(),
                    cpu_percent: metrics.cpu_percent,
                    ram_used_bytes: (metrics.ram_used_gb * 1_073_741_824.0) as i64,
                    disk_used_bytes: (metrics.disk_used_gb * 1_073_741_824.0) as i64,
                    active_connections: 0,
                    active_tunnels: 0,
                    uptime_seconds: metrics.uptime_seconds,
                    timestamp_unix: chrono::Utc::now().timestamp(),
                };

                match client.heartbeat_stream(tonic::Request::new(
                    tokio_stream::iter(vec![hb])
                )).await {
                    Ok(response) => {
                        stream = Some(response.into_inner());
                        stream_alive = true;
                        if let Some(s) = &mut stream {
                            if let Some(Ok(resp)) = s.next().await {
                                for cmd in &resp.commands {
                                    self.execute_command(cmd).await;
                                }
                            }
                        }
                    }
                    Err(e) => {
                        error!("Heartbeat failed: {}", e);
                        stream = None;
                        stream_alive = false;
                        self.reconnect().await?;
                        client = self.client.clone().expect("client not initialized");
                    }
                }
            } else {
                if let Some(s) = &mut stream {
                    match s.next().await {
                        Some(Ok(resp)) => {
                            for cmd in &resp.commands {
                                self.execute_command(cmd).await;
                            }
                        }
                        Some(Err(e)) => {
                            warn!("Stream error: {}", e);
                            stream = None;
                            stream_alive = false;
                        }
                        None => {
                            stream = None;
                            stream_alive = false;
                        }
                    }
                } else {
                    stream_alive = false;
                }
            }
        }
    }

    async fn execute_command(&mut self, command: &str) {
        match command {
            "restart" => {
                info!("Executing restart command");
            }
            "stop" => {
                info!("Executing stop command");
            }
            "update" => {
                info!("Executing update command");
            }
            "wg_up" => {
                info!("Executing WireGuard tunnel setup");
                self.setup_wireguard().await;
            }
            "wg_down" => {
                info!("Executing WireGuard tunnel teardown");
                self.teardown_wireguard().await;
            }
            "pm2_list" => {
                info!("Executing PM2 list command");
                let procs = self.pm2.list_processes();
                info!("PM2 processes found: {}", procs.len());
            }
            _ if command.starts_with("pm2_start:") => {
                let name = command.strip_prefix("pm2_start:").unwrap_or("");
                info!("Executing PM2 start: {}", name);
                match self.pm2.start(name) {
                    Ok(out) => info!("PM2 start result: {}", out),
                    Err(e) => error!("PM2 start failed: {}", e),
                }
            }
            _ if command.starts_with("pm2_stop:") => {
                let name = command.strip_prefix("pm2_stop:").unwrap_or("");
                info!("Executing PM2 stop: {}", name);
                let _ = self.pm2.stop(name);
            }
            _ if command.starts_with("pm2_restart:") => {
                let name = command.strip_prefix("pm2_restart:").unwrap_or("");
                info!("Executing PM2 restart: {}", name);
                let _ = self.pm2.restart(name);
            }
            _ if command.starts_with("pm2_scale:") => {
                let rest = command.strip_prefix("pm2_scale:").unwrap_or("");
                let parts: Vec<&str> = rest.split(':').collect();
                if parts.len() == 2 {
                    let name = parts[0];
                    if let Ok(n) = parts[1].parse::<i32>() {
                        info!("Executing PM2 scale: {} to {} instances", name, n);
                        let _ = self.pm2.scale(name, n);
                    }
                }
            }
            _ => {
                info!("Unknown command: {}", command);
            }
        }
    }

    async fn setup_wireguard(&mut self) {
        if !self.config.tunnel.enabled {
            warn!("Tunnel not enabled in config");
            return;
        }

        if !WireGuardManager::is_available() {
            warn!("WireGuard not available — skipping setup");
            return;
        }

        let (pub_key, priv_key) = WireGuardManager::generate_keypair();
        info!("Generated WireGuard keypair. Public: {}...", &pub_key[..16.min(pub_key.len())]);

        // Register with NCC WireGuard orchestrator
        let ncc_http = self.config.control_center.url.replace(":8443", ":9099");
        let register_url = format!("{}/api/v2/wg/peers/register", ncc_http);
        let body = serde_json::json!({
            "agent_id": self.config.agent.id,
            "server_id": "",
            "public_key": pub_key,
            "endpoint": format!("{}:{}", self.config.agent.name, self.config.tunnel.listen_port_range.0),
        });

        let client = reqwest::Client::new();
        let resp = match client.post(&register_url).json(&body).send().await {
            Ok(r) => r,
            Err(e) => { warn!("Failed to register WG key with NCC: {}", e); return; }
        };

        let peer_data: serde_json::Value = match resp.json().await {
            Ok(d) => d,
            Err(e) => { warn!("Failed to parse WG registration response: {}", e); return; }
        };

        let allocated_ip = peer_data["data"]["allocated_ip"].as_str().unwrap_or("100.64.0.2");
        info!("WireGuard IP allocated: {}", allocated_ip);

        // Get peer config from NCC
        let config_url = format!("{}/api/v2/wg/peers/{}/config", ncc_http, self.config.agent.id);
        let config_resp = match client.get(&config_url).send().await {
            Ok(r) => r,
            Err(e) => { warn!("Failed to get WG config: {}", e); return; }
        };
        let wg_config: serde_json::Value = match config_resp.json().await {
            Ok(d) => d,
            Err(e) => { warn!("Failed to parse WG config: {}", e); return; }
        };

        let ncc_pub = wg_config["data"]["ncc_public_key"].as_str().unwrap_or("");
        let ncc_ep = wg_config["data"]["ncc_endpoint"].as_str().unwrap_or("");

        let config = WireGuardConfig {
            private_key: priv_key,
            public_key: pub_key,
            allocated_ip: allocated_ip.to_string(),
            listen_port: self.config.tunnel.listen_port_range.0,
            ncc_public_key: ncc_pub.to_string(),
            ncc_endpoint: ncc_ep.to_string(),
            ncc_ip: "100.64.0.1".to_string(),
        };

        if let Err(e) = self.wg.configure(config) {
            error!("WireGuard configure failed: {}", e);
            return;
        }

        if let Err(e) = self.wg.up() {
            error!("WireGuard up failed: {}", e);
        }
    }

    async fn teardown_wireguard(&self) {
        if let Err(e) = self.wg.down() {
            error!("WireGuard down failed: {}", e);
        }
    }

    async fn reconnect(&mut self) -> Result<()> {
        info!("Attempting reconnection...");
        let backoff = [1, 2, 5, 10, 30, 60];

        for (i, delay) in backoff.iter().enumerate() {
            tokio::time::sleep(Duration::from_secs(*delay)).await;

            match self.build_channel().await {
                Ok(channel) => {
                    let mut client = AgentServiceClient::new(channel);

                    let metrics = self.metrics.collect();
                    let request = RegisterAgentRequest {
                        agent_id: self.config.agent.id.clone(),
                        hostname: self.config.agent.name.clone(),
                        os_type: std::env::consts::OS.to_string(),
                        os_version: String::new(),
                        agent_version: env!("CARGO_PKG_VERSION").to_string(),
                        cpu_model: String::new(),
                        cpu_cores: num_cpus::get() as i32,
                        ram_total_bytes: (metrics.ram_total_gb * 1_073_741_824.0) as i64,
                        disk_total_bytes: (metrics.disk_total_gb * 1_073_741_824.0) as i64,
                        ip_addresses: vec![],
                    };

                    if let Ok(response) = client.register_agent(request).await {
                        let resp = response.into_inner();
                        self.session_token = Some(resp.session_token);
                        self.client = Some(client);
                        info!("Reconnected successfully (attempt {})", i + 1);
                        return Ok(());
                    }
                }
                Err(e) => {
                    error!("Reconnect attempt {} failed: {}", i + 1, e);
                }
            }
        }

        Err(anyhow::anyhow!(
            "Failed to reconnect after {} attempts",
            backoff.len()
        ))
    }

    pub async fn request_tunnel(
        &mut self,
        target_agent: &str,
        target_service: &str,
    ) -> Result<String> {
        let client = self.client.as_mut().expect("client not initialized");

        let request = TunnelRequest {
            source_agent_id: self.config.agent.id.clone(),
            target_agent_id: target_agent.to_string(),
            target_service: target_service.to_string(),
        };

        let response = client.request_tunnel(request).await?;
        let resp = response.into_inner();

        info!(
            "Tunnel established: {} → {}",
            resp.tunnel_id, resp.peer_address
        );
        Ok(resp.tunnel_id)
    }
}
