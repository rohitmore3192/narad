# Narad Admin Guide — Monitoring

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / DevOps

## Monitoring Architecture

```
NCC (Prometheus /metrics) → Prometheus → Grafana Dashboards
                          → AlertManager → Email/Slack/SMS/PagerDuty
Narad Agents → gRPC Heartbeat → NCC Health Engine → Alerts
```

## Key Metrics

| Metric | Source | Alert Threshold |
|--------|--------|-----------------|
| narad_servers_online | NCC | < 90% of total |
| narad_active_connections | NCC | Drop > 20% in 5min |
| narad_active_tunnels | NCC | Any tunnel down > 60s |
| narad_active_alerts | NCC | Critical alerts > 0 |
| Agent heartbeat | Agent | > 10s gap |
| API latency (p95) | NCC | > 200ms |

## Prometheus Configuration

```yaml
scrape_configs:
  - job_name: 'narad-ncc'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'
    scrape_interval: 15s
```

## Grafana Dashboards

Pre-built dashboards covering:
- System Overview (health score, server count, alerts)
- Server Health (CPU, RAM, Disk per server)
- Connection Status (protocol, latency, throughput)
- AI Agent Performance (13 agents)
- Operations (BOD/EOD status)

## Alert Channels

| Channel | Configuration | Severity |
|---------|--------------|----------|
| Email | SMTP settings | All |
| Slack | Webhook URL | Warning+ |
| SMS | Twilio API | Critical |
| PagerDuty | Integration key | Critical |
| Teams | Webhook URL | Warning+ |

## Dashboard

Access real-time monitoring at `http://localhost:5173/dashboard`
- Health score gauge
- Server online/offline counts
- Active connections & tunnels
- Recent alerts table
- System resources (CPU/RAM/Network/Disk)
