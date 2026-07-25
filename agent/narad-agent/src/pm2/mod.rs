use serde::{Deserialize, Serialize};
use std::process::Command;
use tracing::{error, info, warn};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Pm2Process {
    pub pm2_id: i32,
    pub name: String,
    pub namespace: String,
    pub status: String,
    pub pid: Option<i32>,
    pub cpu_percent: f64,
    pub memory_mb: f64,
    pub uptime_seconds: i64,
    pub restarts: i32,
    pub unstable_restarts: i32,
    pub exec_mode: String,
    pub instances: i32,
    pub node_version: String,
    pub script_path: String,
    pub exec_interpreter: String,
    pub watch_enabled: bool,
    pub env_vars: std::collections::HashMap<String, String>,
    pub created_at: u64,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct Pm2LogEntry {
    pub process_name: String,
    pub pm2_id: i32,
    pub stream: String,
    pub message: String,
    pub timestamp: u64,
}

pub struct Pm2Manager {
    available: bool,
}

impl Pm2Manager {
    pub fn new() -> Self {
        let available = Self::check_available();
        if !available {
            warn!("PM2 not found on this system — PM2 management disabled");
        }
        Self { available }
    }

    fn check_available() -> bool {
        Command::new("pm2")
            .arg("--version")
            .output()
            .map(|o| o.status.success())
            .unwrap_or(false)
    }

    pub fn is_available(&self) -> bool {
        self.available
    }

    pub fn list_processes(&self) -> Vec<Pm2Process> {
        if !self.available {
            return vec![];
        }

        let output = match Command::new("pm2").arg("jlist").output() {
            Ok(o) => o,
            Err(e) => {
                error!("pm2 jlist failed: {}", e);
                return vec![];
            }
        };

        if !output.status.success() {
            error!("pm2 jlist returned non-zero: {:?}", output.status);
            return vec![];
        }

        let raw: Vec<serde_json::Value> = match serde_json::from_slice(&output.stdout) {
            Ok(v) => v,
            Err(e) => {
                error!("failed to parse pm2 jlist JSON: {}", e);
                return vec![];
            }
        };

        raw.into_iter()
            .filter_map(|v| {
                let env = v.get("pm2_env").or(v.get("pm2_env"))?;
                let monit = v.get("monit").or(v.get("monit"))?;

                Some(Pm2Process {
                    pm2_id: env.get("pm_id")?.as_i64()? as i32,
                    name: env.get("name")?.as_str()?.to_string(),
                    namespace: env
                        .get("namespace")
                        .and_then(|n| n.as_str())
                        .unwrap_or("default")
                        .to_string(),
                    status: env.get("status")?.as_str()?.to_string(),
                    pid: env.get("pid").and_then(|p| p.as_i64()).map(|p| p as i32),
                    cpu_percent: monit.get("cpu").and_then(|c| c.as_f64()).unwrap_or(0.0),
                    memory_mb: monit
                        .get("memory")
                        .and_then(|m| m.as_f64())
                        .unwrap_or(0.0)
                        / 1_048_576.0,
                    uptime_seconds: env
                        .get("pm_uptime")
                        .and_then(|u| u.as_i64())
                        .unwrap_or(0)
                        / 1000,
                    restarts: env
                        .get("restart_time")
                        .and_then(|r| r.as_i64())
                        .unwrap_or(0) as i32,
                    unstable_restarts: env
                        .get("unstable_restarts")
                        .and_then(|r| r.as_i64())
                        .unwrap_or(0) as i32,
                    exec_mode: env
                        .get("exec_mode")
                        .and_then(|e| e.as_str())
                        .unwrap_or("fork")
                        .to_string(),
                    instances: env
                        .get("instances")
                        .and_then(|i| i.as_i64())
                        .unwrap_or(1) as i32,
                    node_version: env
                        .get("node_version")
                        .and_then(|v| v.as_str())
                        .unwrap_or("")
                        .to_string(),
                    script_path: env
                        .get("pm_exec_path")
                        .or(env.get("script_path"))
                        .and_then(|p| p.as_str())
                        .unwrap_or("")
                        .to_string(),
                    exec_interpreter: env
                        .get("exec_interpreter")
                        .and_then(|i| i.as_str())
                        .unwrap_or("node")
                        .to_string(),
                    watch_enabled: env.get("watch").and_then(|w| w.as_bool()).unwrap_or(false),
                    env_vars: env
                        .get("env")
                        .and_then(|e| e.as_object())
                        .map(|obj| {
                            obj.iter()
                                .map(|(k, v)| {
                                    (k.clone(), v.as_str().unwrap_or("").to_string())
                                })
                                .collect()
                        })
                        .unwrap_or_default(),
                    created_at: env
                        .get("created_at")
                        .and_then(|c| c.as_u64())
                        .unwrap_or(0),
                })
            })
            .collect()
    }

    pub fn start(&self, name: &str) -> Result<String, String> {
        let output = Command::new("pm2")
            .args(["start", name])
            .output()
            .map_err(|e| format!("pm2 start failed: {}", e))?;

        info!("pm2 start {}: {:?}", name, output.status);
        Ok(String::from_utf8_lossy(&output.stdout).to_string())
    }

    pub fn stop(&self, name: &str) -> Result<String, String> {
        let output = Command::new("pm2")
            .args(["stop", name])
            .output()
            .map_err(|e| format!("pm2 stop failed: {}", e))?;

        info!("pm2 stop {}: {:?}", name, output.status);
        Ok(String::from_utf8_lossy(&output.stdout).to_string())
    }

    pub fn restart(&self, name: &str) -> Result<String, String> {
        let output = Command::new("pm2")
            .args(["restart", name])
            .output()
            .map_err(|e| format!("pm2 restart failed: {}", e))?;

        info!("pm2 restart {}: {:?}", name, output.status);
        Ok(String::from_utf8_lossy(&output.stdout).to_string())
    }

    pub fn reload(&self, name: &str) -> Result<String, String> {
        let output = Command::new("pm2")
            .args(["reload", name])
            .output()
            .map_err(|e| format!("pm2 reload failed: {}", e))?;

        info!("pm2 reload {}: {:?}", name, output.status);
        Ok(String::from_utf8_lossy(&output.stdout).to_string())
    }

    pub fn delete(&self, name: &str) -> Result<String, String> {
        let output = Command::new("pm2")
            .args(["delete", name])
            .output()
            .map_err(|e| format!("pm2 delete failed: {}", e))?;

        info!("pm2 delete {}: {:?}", name, output.status);
        Ok(String::from_utf8_lossy(&output.stdout).to_string())
    }

    pub fn scale(&self, name: &str, instances: i32) -> Result<String, String> {
        let output = Command::new("pm2")
            .args(["scale", name, &instances.to_string()])
            .output()
            .map_err(|e| format!("pm2 scale failed: {}", e))?;

        info!("pm2 scale {} to {}: {:?}", name, instances, output.status);
        Ok(String::from_utf8_lossy(&output.stdout).to_string())
    }

    pub fn get_logs(
        &self,
        name: &str,
        lines: u32,
    ) -> Result<Vec<Pm2LogEntry>, String> {
        let output = Command::new("pm2")
            .args([
                "logs",
                name,
                "--nostream",
                "--lines",
                &lines.to_string(),
                "--json",
            ])
            .output()
            .map_err(|e| format!("pm2 logs failed: {}", e))?;

        let stdout = String::from_utf8_lossy(&output.stdout);
        let mut entries = Vec::new();

        let timestamp = std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .unwrap_or_default()
            .as_secs();

        for line in stdout.lines() {
            let line = line.trim();
            if line.is_empty() {
                continue;
            }

            if let Ok(parsed) = serde_json::from_str::<serde_json::Value>(line) {
                entries.push(Pm2LogEntry {
                    process_name: name.to_string(),
                    pm2_id: 0,
                    stream: parsed
                        .get("type")
                        .and_then(|t| t.as_str())
                        .unwrap_or("out")
                        .to_string(),
                    message: parsed
                        .get("data")
                        .and_then(|d| d.as_str())
                        .unwrap_or(line)
                        .to_string(),
                    timestamp,
                });
            } else {
                entries.push(Pm2LogEntry {
                    process_name: name.to_string(),
                    pm2_id: 0,
                    stream: "out".to_string(),
                    message: line.to_string(),
                    timestamp,
                });
            }
        }

        Ok(entries)
    }

    pub fn get_process(&self, name: &str) -> Option<Pm2Process> {
        self.list_processes()
            .into_iter()
            .find(|p| p.name == name)
    }
}
