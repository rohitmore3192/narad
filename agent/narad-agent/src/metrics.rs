use sysinfo::{Disks, Networks, System};

#[derive(Debug, Clone)]
pub struct SystemMetrics {
    pub cpu_percent: f64,
    pub ram_total_gb: f64,
    pub ram_used_gb: f64,
    pub disk_total_gb: f64,
    pub disk_used_gb: f64,
    pub network_rx_bytes: u64,
    pub network_tx_bytes: u64,
    pub network_rx_rate_mbps: f64,
    pub network_tx_rate_mbps: f64,
    pub uptime_seconds: u64,
}

pub struct MetricsCollector {
    sys: System,
    prev_rx: u64,
    prev_tx: u64,
    prev_time: std::time::Instant,
}

impl MetricsCollector {
    pub fn new() -> Self {
        let mut sys = System::new_all();
        sys.refresh_all();

        let (rx, tx) = Self::network_totals(&Networks::new_with_refreshed_list());

        Self {
            sys,
            prev_rx: rx,
            prev_tx: tx,
            prev_time: std::time::Instant::now(),
        }
    }

    fn network_totals(networks: &Networks) -> (u64, u64) {
        let mut rx: u64 = 0;
        let mut tx: u64 = 0;
        for (_name, data) in networks.iter() {
            rx = rx.saturating_add(data.received());
            tx = tx.saturating_add(data.transmitted());
        }
        (rx, tx)
    }

    pub fn collect(&mut self) -> SystemMetrics {
        self.sys.refresh_all();
        self.sys.refresh_memory();
        self.sys.refresh_cpu_all();

        let cpu = self.sys.global_cpu_usage() as f64;
        let ram_total = self.sys.total_memory() as f64 / 1_073_741_824.0;
        let ram_used = self.sys.used_memory() as f64 / 1_073_741_824.0;

        let disks = Disks::new_with_refreshed_list();
        let mut disk_total: u64 = 0;
        let mut disk_available: u64 = 0;
        for disk in disks.list() {
            disk_total = disk_total.saturating_add(disk.total_space());
            disk_available = disk_available.saturating_add(disk.available_space());
        }
        let disk_total_gb = disk_total as f64 / 1_073_741_824.0;
        let disk_used_gb = disk_total.saturating_sub(disk_available) as f64 / 1_073_741_824.0;

        let networks = Networks::new_with_refreshed_list();
        let (rx_now, tx_now) = Self::network_totals(&networks);
        let elapsed = self.prev_time.elapsed().as_secs_f64();

        let rx_rate = if elapsed > 0.0 {
            (rx_now.saturating_sub(self.prev_rx) as f64 * 8.0) / (elapsed * 1_000_000.0)
        } else {
            0.0
        };
        let tx_rate = if elapsed > 0.0 {
            (tx_now.saturating_sub(self.prev_tx) as f64 * 8.0) / (elapsed * 1_000_000.0)
        } else {
            0.0
        };

        self.prev_rx = rx_now;
        self.prev_tx = tx_now;
        self.prev_time = std::time::Instant::now();

        SystemMetrics {
            cpu_percent: cpu,
            ram_total_gb: ram_total,
            ram_used_gb: ram_used,
            disk_total_gb,
            disk_used_gb,
            network_rx_bytes: rx_now,
            network_tx_bytes: tx_now,
            network_rx_rate_mbps: rx_rate,
            network_tx_rate_mbps: tx_rate,
            uptime_seconds: System::uptime(),
        }
    }
}
