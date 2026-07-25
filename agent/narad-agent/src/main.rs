use clap::Parser;
use tracing_subscriber::EnvFilter;

mod agent;
mod config;
mod metrics;
mod pm2;
mod wireguard;
mod proxy;
mod setup;

#[derive(Parser)]
#[command(name = "narad-agent")]
#[command(version = "0.1.0")]
#[command(about = "Narad Agent — Universal Connectivity Agent")]
struct Cli {
    #[arg(short, long, default_value = "/etc/narad/agent.yaml")]
    config: String,

    #[arg(short, long, default_value = "info")]
    log_level: String,

    #[arg(long, default_value = "false")]
    setup: bool,

    #[arg(long, default_value = "")]
    ncc_url: String,
}

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    let cli = Cli::parse();

    tracing_subscriber::fmt()
        .with_env_filter(EnvFilter::new(&cli.log_level))
        .json()
        .init();

    tracing::info!("Narad Agent v{} starting", env!("CARGO_PKG_VERSION"));

    if cli.setup {
        run_setup(&cli.ncc_url);
        return Ok(());
    }

    let cfg = config::load(&cli.config)?;
    tracing::info!("Loaded config, NCC: {}", cfg.control_center.url);

    let mut agent = agent::Agent::new(cfg).await?;
    agent.run().await?;

    Ok(())
}

fn run_setup(ncc_url: &str) {
    println!("\n========================================");
    println!("  Narad Agent — Auto Setup");
    println!("========================================\n");

    println!("Detecting server profile...");
    let profile = setup::detect_profile();

    println!("  Hostname:      {}", profile.hostname);
    println!("  OS:            {} ({})", profile.os_type, profile.os_version);
    println!("  CPU Cores:     {}", profile.cpu_cores);
    println!("  RAM:           {:.1} GB", profile.ram_gb);
    println!("  IPs:           {:?}", profile.ip_addresses);

    if !profile.installed_tools.is_empty() {
        println!("  Tools:         {}", profile.installed_tools.join(", "));
    }
    if !profile.runtimes.is_empty() {
        println!("  Runtimes:      {}", profile.runtimes.join(", "));
    }
    if profile.pm2_processes > 0 {
        println!("  PM2 Processes: {}", profile.pm2_processes);
    }
    if profile.iis_sites > 0 {
        println!("  IIS Sites:     {}", profile.iis_sites);
    }
    if profile.docker_containers > 0 {
        println!("  Docker:        {} containers", profile.docker_containers);
    }
    println!("  Recommended:   {}", profile.recommended_hosting);

    let url = if ncc_url.is_empty() {
        println!("\nEnter NCC URL (e.g., 192.168.190.104): ");
        let mut input = String::new();
        std::io::stdin().read_line(&mut input).ok();
        input.trim().to_string()
    } else {
        ncc_url.to_string()
    };

    if url.is_empty() {
        eprintln!("NCC URL required. Use: narad-agent --setup --ncc-url <ip>");
        return;
    }

    println!("\nGenerating configuration...");
    let config = setup::generate_config(&url, &profile);

    let config_dir = if cfg!(target_os = "windows") {
        "C:\\ProgramData\\Narad"
    } else {
        "/etc/narad"
    };

    std::fs::create_dir_all(config_dir).ok();
    let config_path = format!("{}/agent.yaml", config_dir);

    let yaml_str = serde_yaml::to_string(&config).unwrap_or_default();
    std::fs::write(&config_path, &yaml_str).expect("Failed to write config");

    println!("  Config written to: {}", config_path);

    println!("\nInstalling as system service...");
    match setup::install_as_service() {
        Ok(()) => println!("  Service installed and started!"),
        Err(e) => eprintln!("  Service install failed: {} — run manually with: narad-agent", e),
    }

    println!("\n✓ Setup complete! Agent is now running and registered with NCC.");
    println!("  View in dashboard: https://{}:8080/servers\n", url);
}
