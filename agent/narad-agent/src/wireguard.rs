use std::process::Command;
use tracing::{error, info, warn};

#[derive(Debug, Clone)]
pub struct WireGuardConfig {
    pub private_key: String,
    pub public_key: String,
    pub allocated_ip: String,
    pub listen_port: u16,
    pub ncc_public_key: String,
    pub ncc_endpoint: String,
    pub ncc_ip: String,
}

#[derive(Debug, Clone)]
pub struct PeerConfig {
    pub public_key: String,
    pub ip: String,
    pub endpoint: String,
}

pub struct WireGuardManager {
    interface_name: String,
    config: Option<WireGuardConfig>,
    peers: Vec<PeerConfig>,
}

impl WireGuardManager {
    pub fn new(iface: &str) -> Self {
        Self {
            interface_name: iface.to_string(),
            config: None,
            peers: Vec::new(),
        }
    }

    pub fn generate_keypair() -> (String, String) {
        let private = Command::new("wg")
            .arg("genkey")
            .output()
            .map(|o| String::from_utf8_lossy(&o.stdout).trim().to_string())
            .unwrap_or_default();

        if private.is_empty() {
            error!("wg genkey failed — WireGuard not installed?");
            return (String::new(), String::new());
        }

        let mut child = match Command::new("wg")
            .arg("pubkey")
            .stdin(std::process::Stdio::piped())
            .stdout(std::process::Stdio::piped())
            .spawn()
        {
            Ok(c) => c,
            Err(e) => {
                error!("wg pubkey spawn failed: {}", e);
                return (String::new(), private);
            }
        };

        if let Some(stdin) = child.stdin.as_mut() {
            use std::io::Write;
            stdin.write_all(private.as_bytes()).ok();
        }

        let public = child
            .wait_with_output()
            .map(|o| String::from_utf8_lossy(&o.stdout).trim().to_string())
            .unwrap_or_default();

        info!("WireGuard keypair generated (public: {}...)", &public[..16.min(public.len())]);
        (public, private)
    }

    pub fn is_available() -> bool {
        Command::new("wg")
            .arg("--version")
            .output()
            .map(|o| o.status.success())
            .unwrap_or(false)
    }

    pub fn configure(&mut self, cfg: WireGuardConfig) -> Result<(), String> {
        self.config = Some(cfg.clone());

        // Create WireGuard config file
        let config_content = format!(
            "[Interface]\nPrivateKey = {}\nAddress = {}/32\nListenPort = {}\n\n[Peer]\nPublicKey = {}\nEndpoint = {}\nAllowedIPs = 100.64.0.0/10\nPersistentKeepalive = 25\n",
            cfg.private_key,
            cfg.allocated_ip,
            cfg.listen_port,
            cfg.ncc_public_key,
            cfg.ncc_endpoint,
        );

        // Write config to temporary file
        let config_path = if cfg!(target_os = "windows") {
            format!("C:\\ProgramData\\Narad\\{}.conf", self.interface_name)
        } else {
            format!("/etc/wireguard/{}.conf", self.interface_name)
        };
        std::fs::write(&config_path, &config_content)
            .map_err(|e| format!("Failed to write WireGuard config: {}", e))?;

        info!("WireGuard config written to {}", config_path);
        Ok(())
    }

    pub fn add_peer(&mut self, peer: PeerConfig) {
        let peer_config = format!(
            "[Peer]\nPublicKey = {}\nAllowedIPs = {}/32\n",
            peer.public_key, peer.ip
        );

        // Use wg setconf to add peer dynamically
        let output = Command::new("wg")
            .args(["set", &self.interface_name, "peer", &peer.public_key, "allowed-ips", &format!("{}/32", peer.ip)])
            .output();

        match output {
            Ok(out) if out.status.success() => {
                self.peers.push(peer);
                info!("WireGuard peer added to {}", self.interface_name);
            }
            Ok(out) => {
                warn!("wg set failed: {}", String::from_utf8_lossy(&out.stderr));
            }
            Err(e) => {
                error!("wg command failed: {}", e);
            }
        }
    }

    pub fn up(&self) -> Result<(), String> {
        if !Self::is_available() {
            return Err("WireGuard (wg) not found on this system".to_string());
        }

        let output = Command::new("wg-quick")
            .arg("up")
            .arg(&self.interface_name)
            .output()
            .map_err(|e| format!("wg-quick up failed: {}", e))?;

        if output.status.success() {
            info!("WireGuard interface {} is UP", self.interface_name);
            Ok(())
        } else {
            let stderr = String::from_utf8_lossy(&output.stderr);
            Err(format!("wg-quick up failed: {}", stderr))
        }
    }

    pub fn down(&self) -> Result<(), String> {
        let output = Command::new("wg-quick")
            .arg("down")
            .arg(&self.interface_name)
            .output()
            .map_err(|e| format!("wg-quick down failed: {}", e))?;

        info!("WireGuard interface {} is DOWN", self.interface_name);
        Ok(())
    }

    pub fn is_up(&self) -> bool {
        Command::new("wg")
            .arg("show")
            .arg(&self.interface_name)
            .output()
            .map(|o| o.status.success() && !o.stdout.is_empty())
            .unwrap_or(false)
    }

    pub fn get_stats(&self) -> Option<(u64, u64)> {
        let output = Command::new("wg")
            .args(["show", &self.interface_name, "transfer"])
            .output()
            .ok()?;

        let stdout = String::from_utf8_lossy(&output.stdout);
        let parts: Vec<&str> = stdout.split_whitespace().collect();
        if parts.len() >= 2 {
            let rx: u64 = parts[0].parse().unwrap_or(0);
            let tx: u64 = parts[1].parse().unwrap_or(0);
            Some((rx, tx))
        } else {
            None
        }
    }

    pub fn public_key(&self) -> Option<&str> {
        self.config.as_ref().map(|c| c.public_key.as_str())
    }

    pub fn allocated_ip(&self) -> Option<&str> {
        self.config.as_ref().map(|c| c.allocated_ip.as_str())
    }
}
