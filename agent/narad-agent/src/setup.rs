use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::process::Command;

#[derive(Debug, Serialize, Deserialize)]
pub struct ServerProfile {
    pub hostname: String,
    pub os_type: String,
    pub os_version: String,
    pub cpu_cores: i32,
    pub ram_gb: f64,
    pub disk_gb: f64,
    pub ip_addresses: Vec<String>,
    pub installed_tools: Vec<String>,
    pub runtimes: Vec<String>,
    pub recommended_hosting: String,
    pub pm2_processes: i32,
    pub iis_sites: i32,
    pub docker_containers: i32,
    pub windows_services: Vec<String>,
}

pub fn detect_profile() -> ServerProfile {
    let hostname = hostname();
    let os_type = std::env::consts::OS.to_string();
    let os_version = os_version();
    let (cpu, ram, disk) = hardware();
    let ips = ip_addresses();
    let tools = detect_tools();
    let runtimes = detect_runtimes();
    let recommended = recommend_hosting(&tools, &runtimes);
    let pm2 = count_pm2();
    let iis = count_iis();
    let docker = count_docker();
    let win_svcs = detect_windows_services();

    ServerProfile {
        hostname,
        os_type,
        os_version,
        cpu_cores: cpu,
        ram_gb: ram,
        disk_gb: disk,
        ip_addresses: ips,
        installed_tools: tools,
        runtimes,
        recommended_hosting: recommended,
        pm2_processes: pm2,
        iis_sites: iis,
        docker_containers: docker,
        windows_services: win_svcs,
    }
}

fn hostname() -> String {
    Command::new("hostname")
        .output()
        .map(|o| String::from_utf8_lossy(&o.stdout).trim().to_string())
        .unwrap_or_else(|_| "unknown".to_string())
}

fn os_version() -> String {
    if cfg!(target_os = "windows") {
        Command::new("cmd")
            .args(["/c", "ver"])
            .output()
            .map(|o| String::from_utf8_lossy(&o.stdout).trim().to_string())
            .unwrap_or_else(|_| "Windows".to_string())
    } else {
        Command::new("uname")
            .arg("-r")
            .output()
            .map(|o| String::from_utf8_lossy(&o.stdout).trim().to_string())
            .unwrap_or_else(|_| "Linux".to_string())
    }
}

fn hardware() -> (i32, f64, f64) {
    let cpu = num_cpus::get() as i32;

    let mut sys = sysinfo::System::new_all();
    sys.refresh_all();
    let ram = sys.total_memory() as f64 / 1_073_741_824.0;
    let disk = 0.0;

    (cpu, ram, disk)
}

fn ip_addresses() -> Vec<String> {
    let mut ips = Vec::new();
    if let Ok(output) = Command::new("hostname").arg("-I").output() {
        for ip in String::from_utf8_lossy(&output.stdout).split_whitespace() {
            ips.push(ip.to_string());
        }
    }
    if ips.is_empty() {
        if let Ok(output) = Command::new("ipconfig").output() {
            let stdout = String::from_utf8_lossy(&output.stdout);
            for line in stdout.lines() {
                if line.contains("IPv4") {
                    if let Some(ip) = line.split(':').nth(1) {
                        ips.push(ip.trim().to_string());
                    }
                }
            }
        }
    }
    ips
}

fn detect_tools() -> Vec<String> {
    let checks = [
        ("pm2", "pm2", &["--version"] as &[&str]),
        ("docker", "docker", &["--version"]),
        ("git", "git", &["--version"]),
        ("node", "node", &["--version"]),
        ("npm", "npm", &["--version"]),
        ("dotnet", "dotnet", &["--version"]),
        ("python3", "python3", &["--version"]),
        ("python", "python", &["--version"]),
        ("java", "java", &["--version"]),
        ("go", "go", &["version"]),
        ("cargo", "cargo", &["--version"]),
        ("php", "php", &["--version"]),
        ("wg", "wg", &["--version"]),
        ("nginx", "nginx", &["-v"]),
        ("redis-cli", "redis-cli", &["--version"]),
        ("psql", "psql", &["--version"]),
        ("kubectl", "kubectl", &["version"]),
    ];

    let mut tools = Vec::new();
    for (name, cmd, args) in &checks {
        if Command::new(cmd).args(*args).output().map(|o| o.status.success()).unwrap_or(false) {
            tools.push(name.to_string());
        }
    }

    // Special checks for Windows
    if cfg!(target_os = "windows") {
        if Command::new("sc").args(["query", "W3SVC"]).output().map(|o| o.status.success()).unwrap_or(false) {
            tools.push("iis".to_string());
        }
    }

    tools
}

fn detect_runtimes() -> Vec<String> {
    let mut runtimes = Vec::new();
    let tools = detect_tools();

    if tools.iter().any(|t| t == "node") { runtimes.push("nodejs".to_string()); }
    if tools.iter().any(|t| t == "dotnet") { runtimes.push("dotnet".to_string()); }
    if tools.iter().any(|t| t == "python3" || t == "python") { runtimes.push("python".to_string()); }
    if tools.iter().any(|t| t == "java") { runtimes.push("java".to_string()); }
    if tools.iter().any(|t| t == "go") { runtimes.push("go".to_string()); }
    if tools.iter().any(|t| t == "cargo") { runtimes.push("rust".to_string()); }
    if tools.iter().any(|t| t == "php") { runtimes.push("php".to_string()); }
    if tools.iter().any(|t| t == "docker") { runtimes.push("container".to_string()); }

    runtimes
}

fn recommend_hosting(tools: &[String], _runtimes: &[String]) -> String {
    if tools.iter().any(|t| t == "iis") { return "iis".to_string(); }
    if tools.iter().any(|t| t == "pm2") { return "pm2".to_string(); }
    if tools.iter().any(|t| t == "docker") { return "docker".to_string(); }
    if cfg!(target_os = "windows") { return "windows_service".to_string(); }
    "systemd".to_string()
}

fn count_pm2() -> i32 {
    if let Ok(output) = Command::new("pm2").arg("jlist").output() {
        if let Ok(parsed) = serde_json::from_slice::<Vec<serde_json::Value>>(&output.stdout) {
            return parsed.len() as i32;
        }
    }
    0
}

fn count_iis() -> i32 {
    if cfg!(target_os = "windows") {
        if let Ok(output) = Command::new("cmd").args(["/c", "%systemroot%\\system32\\inetsrv\\appcmd list site /text:name"]).output() {
            return String::from_utf8_lossy(&output.stdout).lines().filter(|l| !l.trim().is_empty()).count() as i32;
        }
    }
    0
}

fn count_docker() -> i32 {
    if let Ok(output) = Command::new("docker").args(["ps", "-q"]).output() {
        return String::from_utf8_lossy(&output.stdout).lines().filter(|l| !l.trim().is_empty()).count() as i32;
    }
    0
}

fn detect_windows_services() -> Vec<String> {
    if !cfg!(target_os = "windows") { return vec![]; }
    let mut svcs = Vec::new();
    let names = ["MSSQLSERVER", "SQLSERVERAGENT", "W3SVC", "RabbitMQ", "redis"];
    for name in &names {
        if Command::new("sc").args(["query", name]).output().map(|o| o.status.success()).unwrap_or(false) {
            svcs.push(name.to_string());
        }
    }
    svcs
}

pub fn generate_config(ncc_url: &str, profile: &ServerProfile) -> serde_yaml::Mapping {
    use serde_yaml::Value;
    let mut config = serde_yaml::Mapping::new();

    let mut agent = serde_yaml::Mapping::new();
    agent.insert(Value::String("id".into()), Value::String(format!("agent-{}-{}", profile.hostname, uuid_simple())));
    agent.insert(Value::String("name".into()), Value::String(profile.hostname.clone()));
    config.insert(Value::String("agent".into()), Value::Mapping(agent));

    let mut cc = serde_yaml::Mapping::new();
    cc.insert(Value::String("url".into()), Value::String(format!("https://{}:8443", ncc_url)));
    config.insert(Value::String("control_center".into()), Value::Mapping(cc));

    let mut tls = serde_yaml::Mapping::new();
    tls.insert(Value::String("ca_file".into()), Value::String("/etc/narad/certs/ca.crt".into()));
    tls.insert(Value::String("cert_file".into()), Value::String("/etc/narad/certs/agent.crt".into()));
    tls.insert(Value::String("key_file".into()), Value::String("/etc/narad/certs/agent.key".into()));
    config.insert(Value::String("tls".into()), Value::Mapping(tls));

    let mut tunnel = serde_yaml::Mapping::new();
    tunnel.insert(Value::String("enabled".into()), Value::Bool(true));
    let mut range = serde_yaml::Mapping::new();
    range.insert(Value::String("0".into()), Value::Number(51820.into()));
    range.insert(Value::String("1".into()), Value::Number(51820.into()));
    tunnel.insert(Value::String("listen_port_range".into()), Value::Mapping(range));
    config.insert(Value::String("tunnel".into()), Value::Mapping(tunnel));

    config
}

fn uuid_simple() -> String {
    format!("{:08x}", rand::random::<u32>())
}

pub fn install_as_service() -> Result<(), String> {
    if cfg!(target_os = "linux") {
        let unit = r#"[Unit]
Description=Narad Infrastructure Agent
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/narad-agent --config /etc/narad/agent.yaml
Restart=always
RestartSec=10
User=root
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
"#;
        std::fs::write("/etc/systemd/system/narad-agent.service", unit)
            .map_err(|e| format!("Write service file: {}", e))?;

        Command::new("systemctl").args(["daemon-reload"]).output().ok();
        Command::new("systemctl").args(["enable", "narad-agent"]).output().ok();
        Command::new("systemctl").args(["start", "narad-agent"]).output().ok();

        Ok(())
    } else if cfg!(target_os = "windows") {
        let exe = std::env::current_exe().map_err(|e| format!("Get exe path: {}", e))?;
        let exe_path = exe.display().to_string();
        Command::new("sc").args(["create", "NaradAgent", "binPath=", &format!("{} --config C:\\ProgramData\\Narad\\agent.yaml", exe_path), "start=", "auto"]).output().ok();
        Command::new("sc").args(["start", "NaradAgent"]).output().ok();
        Ok(())
    } else {
        Err("Unsupported OS for service installation".to_string())
    }
}
