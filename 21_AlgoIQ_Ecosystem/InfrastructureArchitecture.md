# AlgoIQ Ecosystem — Infrastructure Architecture

> **Version:** 1.0.0  
> **Status:** Approved  
> **Last Updated:** 17-Jul-2026  
> **Owner:** Infrastructure / DevOps  
> **Audience:** Engineering, SRE, DevOps, Architects

---

## Table of Contents

1. [Architecture Overview](#overview)
2. [Server Topology](#server-topology)
3. [Network Architecture](#network-architecture)
4. [Database Architecture](#database-architecture)
5. [High Availability Design](#high-availability)
6. [Load Balancing](#load-balancing)
7. [API Gateway Setup](#api-gateway)
8. [WebSocket Infrastructure](#websocket-infrastructure)
9. [Storage Architecture](#storage-architecture)
10. [Backup Architecture](#backup-architecture)
11. [Security Zones](#security-zones)
12. [Environment Separation](#environment-separation)
13. [Disaster Recovery](#disaster-recovery)
14. [Capacity Planning](#capacity-planning)

---

## Architecture Overview {#overview}

The AlgoIQ Infrastructure follows a **multi-cloud, multi-region, containerized microservices architecture** with the following principles:

- **High Availability:** No single point of failure at any layer
- **Horizontal Scalability:** All services designed for horizontal scaling
- **Infrastructure as Code:** Terraform for all infrastructure provisioning
- **GitOps:** ArgoCD for declarative application deployments
- **Observability:** Prometheus + Grafana + Loki + Jaeger stack
- **Security by Default:** Zero-trust network, mTLS, encrypted data at rest and in transit

### Cloud Providers
| Provider | Region | Purpose |
|----------|--------|---------|
| AWS | ap-south-1 (Mumbai) | Primary production |
| AWS | ap-south-1 (AZ-a, AZ-b, AZ-c) | Multi-AZ redundancy |
| GCP | asia-south1 (Mumbai) | BCP/DR site |
| On-Premise | Mumbai DC | Colocated exchange connectivity |

### Infrastructure Layers
```
┌──────────────────────────────────────────────────────┐
│                   CLIENT LAYER                        │
│  Web Browsers │ Mobile Apps │ FIX Clients │ API       │
└──────────────────────┬───────────────────────────────┘
                       │
┌──────────────────────▼───────────────────────────────┐
│                  EDGE LAYER                           │
│  CloudFront CDN │ WAF │ Shield │ Global Accelerator   │
└──────────────────────┬───────────────────────────────┘
                       │
┌──────────────────────▼───────────────────────────────┐
│                 GATEWAY LAYER                         │
│  ALB │ NLB │ API Gateway │ Garuda (Internal GW)      │
└──────────────────────┬───────────────────────────────┘
                       │
┌──────────────────────▼───────────────────────────────┐
│               APPLICATION LAYER (EKS)                 │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐              │
│  │  Engine  │ │  Engine  │ │  Engine  │ ...          │
│  │   Pods   │ │   Pods   │ │   Pods   │              │
│  └──────────┘ └──────────┘ └──────────┘              │
│  Istio Service Mesh │ Envoy Sidecars                 │
└──────────────────────┬───────────────────────────────┘
                       │
┌──────────────────────▼───────────────────────────────┐
│                  DATA LAYER                           │
│  PostgreSQL │ Redis │ Kafka │ Elasticsearch │ S3     │
│  ClickHouse │ MLflow │ Feast │ Consul │ Vault        │
└──────────────────────────────────────────────────────┘
```

---

## Server Topology {#server-topology}

### Compute Tier — Kubernetes (EKS)

| Node Group | Instance Type | vCPU | RAM | Count (Min/Max) | Purpose |
|------------|--------------|------|-----|-----------------|---------|
| System | c6i.xlarge | 4 | 8GB | 3/6 | Istio, monitoring, logging |
| General | m6i.2xlarge | 8 | 32GB | 6/20 | Standard microservices |
| Compute | c6i.4xlarge | 16 | 32GB | 3/10 | Ganesh, Vega, Manthan |
| Memory | r6i.2xlarge | 8 | 64GB | 3/10 | Lakshmi, Redis |
| Latency | c6i.8xlarge | 32 | 64GB | 2/6 | Surya, Rakshak |
| GPU | g5.2xlarge | 8 | 32GB + A10G | 1/4 | Manthan (training/inference) |

### Bare Metal / Colocated (Mumbai DC)

| Server | Purpose | Specs |
|--------|---------|-------|
| FIX Gateway 1-2 | Exchange FIX connectivity | 2× Xeon 16C, 64GB RAM, 10Gbps |
| Market Data 1-4 | Exchange multicast reception | 2× Xeon 8C, 128GB RAM, 40Gbps |
| Order Router 1-2 | Low-latency order routing | 2× Xeon 16C, 64GB RAM, 10Gbps |
| Cross-Connect 1-2 | AWS Direct Connect termination | • |

### Pod Distribution (Production)
| Engine | Min Pods | Max Pods | CPU/Pod | Memory/Pod | Node Group |
|--------|----------|----------|---------|------------|------------|
| Ganesh | 3 | 20 | 4 | 4GB | Compute |
| Lakshmi | 3 | 15 | 4 | 8GB | Memory |
| Suchak | 2 | 10 | 2 | 2GB | General |
| Surya | 3 | 12 | 8 | 8GB | Latency |
| Vega | 3 | 12 | 4 | 8GB | Compute |
| Garuda | 2 | 10 | 2 | 2GB | General |
| Kavach | 2 | 8 | 2 | 2GB | General |
| Rakshak | 3 | 12 | 4 | 8GB | Latency |
| Manthan | 2 | 8 | 4 | 8GB | GPU/Compute |
| Chitragupta | 2 | 8 | 2 | 4GB | General |

---

## Network Architecture {#network-architecture}

### VPC Design (AWS ap-south-1)
```
VPC: 10.0.0.0/16 (algoiq-prod-vpc)
├── Public Subnets
│   ├── 10.0.1.0/24  (ap-south-1a) — ALB, NAT GW, Bastion
│   ├── 10.0.2.0/24  (ap-south-1b) — ALB, NAT GW
│   └── 10.0.3.0/24  (ap-south-1c) — ALB, NAT GW
│
├── Private Subnets — Application
│   ├── 10.0.10.0/24 (ap-south-1a) — EKS Worker Nodes
│   ├── 10.0.11.0/24 (ap-south-1b) — EKS Worker Nodes
│   └── 10.0.12.0/24 (ap-south-1c) — EKS Worker Nodes
│
├── Private Subnets — Data
│   ├── 10.0.20.0/24 (ap-south-1a) — RDS, ElastiCache, ES
│   ├── 10.0.21.0/24 (ap-south-1b) — RDS, ElastiCache, ES
│   └── 10.0.22.0/24 (ap-south-1c) — RDS, ElastiCache, ES
│
├── Private Subnets — Secure
│   ├── 10.0.30.0/24 (ap-south-1a) — Vault, HSM, Secrets
│   ├── 10.0.31.0/24 (ap-south-1b) — Vault, HSM, Secrets
│   └── 10.0.32.0/24 (ap-south-1c) — Vault, HSM, Secrets
│
└── Transit Gateway Attachment
    └── AWS Direct Connect → Mumbai DC (1Gbps × 2)
```

### Connectivity
| Connection | Technology | Bandwidth | Redundancy |
|------------|------------|-----------|------------|
| Internet | AWS Internet Gateway | Multi-Gbps | Multi-AZ |
| AWS ↔ Mumbai DC | AWS Direct Connect | 1Gbps × 2 | Dual path |
| AWS ↔ GCP | Site-to-Site VPN | 1Gbps | Dual tunnel |
| Inter-AZ | AWS Backbone | 10Gbps | Native |
| Exchange ↔ Mumbai DC | Leased Line | 100Mbps × 2 | Dual path |
| Exchange ↔ Mumbai DC | NSE Co-location | 10Gbps | Dedicated |

### DNS Architecture
| Zone | Service | TTL | Purpose |
|------|---------|-----|---------|
| algoiq.com | Route 53 (Public) | 60s | Public-facing services |
| algoiq.internal | Route 53 (Private) | 10s | Internal service discovery |
| *.svc.cluster.local | CoreDNS | 5s | Kubernetes service discovery |
| algoiq.dc | Unbound (DC) | 10s | Colocation services |

### Network Security
```
Internet
   │
   ▼
AWS Shield Advanced (DDoS Protection)
   │
   ▼
AWS WAF (Web Application Firewall)
   │
   ▼
CloudFront CDN
   │
   ▼
Application Load Balancer (TLS termination)
   │
   ▼
Application (Private Subnets — No direct internet access)
   │
   ▼
Data Tier (Private Subnets — No internet access)
```

### Firewall Rules (Security Groups)
| Source | Destination | Port | Protocol | Purpose |
|--------|-------------|------|----------|---------|
| ALB | EKS Nodes | 8443 | TCP | App traffic |
| EKS Nodes | RDS | 5432 | TCP | Database |
| EKS Nodes | ElastiCache | 6379 | TCP | Redis |
| EKS Nodes | MSK | 9094 | TCP | Kafka |
| EKS Nodes | Elasticsearch | 9200 | TCP | Search |
| EKS Nodes | Vault | 8200 | TCP | Secrets |
| DC Servers | EKS Nodes | 8443 | TCP | Order flow |
| Bastion | EKS Nodes | 22 | TCP | SSH (emergency) |

---

## Database Architecture {#database-architecture}

### PostgreSQL Cluster (Amazon RDS — Primary)

```
┌─────────────────────────────────────────┐
│           PostgreSQL Cluster             │
│          db.r6i.2xlarge × 3             │
├─────────────────────────────────────────┤
│                                         │
│  ┌───────────┐      Synchronous        │
│  │  Primary   │◄──────────────────────►│
│  │  (Writer)  │                         │
│  │  AZ-a      │    ┌───────────┐        │
│  └─────┬─────┘    │  Standby 1 │        │
│        │          │  (Reader)  │        │
│        │          │  AZ-b      │        │
│        │          └─────┬─────┘        │
│        │                │               │
│        │   Asynchronous │              │
│        │     Replication │              │
│        │                │               │
│        ▼                ▼               │
│  ┌───────────┐   ┌───────────┐         │
│  │ Replica 1 │   │ Replica 2 │         │
│  │ (Reader)  │   │ (Reader)  │         │
│  │ AZ-c      │   │ AZ-b      │         │
│  └───────────┘   └───────────┘         │
│                                         │
│  Storage: 2TB gp3 (12,000 IOPS)        │
│  Multi-AZ: Enabled                      │
│  Auto Minor Version Upgrade: Yes        │
│  Backup Retention: 35 days              │
│  Deletion Protection: Enabled           │
└─────────────────────────────────────────┘
```

### Database Instance Configuration
| Parameter | Value |
|-----------|-------|
| Engine | PostgreSQL 15.x |
| Instance Class | db.r6i.2xlarge (8 vCPU, 64GB) |
| Storage | 2TB gp3, 12,000 provisioned IOPS |
| Multi-AZ | Yes (1 Primary + 1 Standby + 2 Read Replicas) |
| Maintenance Window | Sun 03:00-06:00 IST |
| Backup Window | 02:00-04:00 IST |
| Log Exports | PostgreSQL logs → CloudWatch |

### Database Schemas (Logical)
| Schema | Engine/Service | Isolation |
|--------|---------------|-----------|
| `lakshmi_core` | Lakshmi | Shared |
| `ganesh_analytics` | Ganesh | Dedicated |
| `vega_risk` | Vega | Dedicated |
| `surya_orders` | Surya | Dedicated |
| `kavach_auth` | Kavach | Dedicated |
| `chitragupta_audit` | Chitragupta | Dedicated (immutable) |
| `odin_trading` | ODIN | Dedicated |
| `talkoffice_ops` | TalkOffice | Dedicated |
| `strategy_factory` | Strategy Factory | Dedicated |
| `aiap_reports` | Reporting | Shared Read-Only |

### Redis Cluster (Amazon ElastiCache)
```
┌──────────────────────────────────────────┐
│         Redis Cluster (6.2+)              │
│     cache.r6g.large × 6 (3 shards)       │
├──────────────────────────────────────────┤
│                                          │
│  Shard 0: Primary (AZ-a) + Replica (AZ-b)│
│  Shard 1: Primary (AZ-b) + Replica (AZ-c)│
│  Shard 2: Primary (AZ-c) + Replica (AZ-a)│
│                                          │
│  Cluster Mode: Enabled                   │
│  Encryption: At-rest + In-transit (TLS)  │
│  Auth: Redis AUTH + RBAC                 │
│  Eviction: volatile-lru                  │
│  Max Memory: 12.3GB per shard            │
└──────────────────────────────────────────┘
```

### Redis Usage by Engine
| Engine | Usage | Key Pattern | TTL |
|--------|-------|-------------|-----|
| Ganesh | Greeks cache | `greeks:{symbol}:{expiry}` | 5 min |
| Lakshmi | Reference data cache | `ref:{type}:{key}` | 1 hr |
| Surya | Order state cache | `order:{order_id}` | EOD |
| Vega | Risk state cache | `risk:{entity_type}:{entity_id}` | Configurable |
| Kavach | Token/session cache | `token:{jti}`, `session:{sid}` | Token TTL |
| Rakshak | Guard state cache | `guard:{rule}:{entity}` | Real-time |
| Garuda | Rate limit counters | `ratelimit:{tier}:{client}:{window}` | Window |
| Suchak | Notification dedup | `notif:{type}:{user}:{hash}` | 24 hr |

### Kafka (Amazon MSK)
```
┌──────────────────────────────────────────┐
│         Kafka Cluster (MSK)               │
│       kafka.m7g.large × 6                │
├──────────────────────────────────────────┤
│  Topics (Key Topics):                    │
│  ├── market.ticks (50 partitions)        │
│  ├── market.ohlcv (10 partitions)        │
│  ├── orders.events (30 partitions)       │
│  ├── executions.fills (30 partitions)    │
│  ├── risk.alerts (10 partitions)         │
│  ├── audit.events (20 partitions)        │
│  ├── notifications.queue (10 partitions) │
│  └── system.metrics (5 partitions)       │
│                                          │
│  Retention: 7 days (market), 30 days (audit) │
│  Replication Factor: 3                   │
│  Min ISR: 2                              │
│  Encryption: TLS + KMS                   │
└──────────────────────────────────────────┘
```

### Elasticsearch (Amazon OpenSearch)
```
┌──────────────────────────────────────────┐
│      OpenSearch Cluster (2.7+)            │
│    r6g.large.search × 6 (3 AZ)           │
├──────────────────────────────────────────┤
│  Indices:                                │
│  ├── audit-{YYYY.MM}—Audit logs          │
│  ├── applogs-{YYYY.MM.DD}—App logs       │
│  ├── metrics-{YYYY.MM.DD}—System metrics │
│  ├── trades-{YYYY.MM}—Trade history      │
│  └── apilogs-{YYYY.MM.DD}—API logs       │
│                                          │
│  Dedicated Master: 3 × m6g.large         │
│  Hot Storage: EBS gp3 1TB                │
│  UltraWarm: EBS 5TB                      │
│  Snapshot: Daily → S3                    │
└──────────────────────────────────────────┘
```

### Analytical Database (ClickHouse)
| Attribute | Detail |
|-----------|--------|
| Deployment | Self-managed on EKS |
| Cluster | 2 shards × 2 replicas |
| Storage | EBS gp3 500GB |
| Use Cases | Market data analytics, backtesting queries, P&L aggregation |
| Replication | ClickHouse internal |

---

## High Availability Design {#high-availability}

### Availability Targets
| Tier | Services | Uptime SLA | RTO | RPO |
|------|----------|------------|-----|-----|
| Tier-0 | Surya, Vega, Rakshak, Connector Hub | 99.99% (4.3 min/month) | <1 min | 0 |
| Tier-1 | Lakshmi, Ganesh, Kavach, ODIN | 99.95% (21.9 min/month) | <5 min | <1 min |
| Tier-2 | Suchak, Garuda, Chitragupta | 99.9% (43.8 min/month) | <15 min | <5 min |
| Tier-3 | Manthan, SimuTrade, Monitoring | 99.5% (3.65 hr/month) | <1 hr | <1 hr |

### HA Patterns
| Pattern | Implementation | Applies To |
|---------|---------------|------------|
| Active-Active | Multi-AZ K8s pods, ALB | All engines |
| Active-Passive | RDS Multi-AZ | PostgreSQL |
| Leader-Follower | Redis cluster | Redis |
| Quorum-based | Kafka ISR=2, RF=3 | Kafka |
| Circuit Breaker | Istio + Rakshak | Inter-service calls |
| Graceful Degradation | Cache fallback, read-only mode | All engines |

---

## Load Balancing {#load-balancing}

### Public Load Balancers
| Balancer | Type | Listeners | Targets |
|----------|------|-----------|---------|
| ALB-Public-Web | Application (ALB) | 443 (HTTPS/HTTP2) → EKS | Web UIs, REST API |
| NLB-Public-FIX | Network (NLB) | 443 (TLS) → EKS | FIX API |
| NLB-Public-WS | Network (NLB) | 443 (TLS) → EKS | WebSocket |
| ALB-Internal | Application (ALB) | 8443 (HTTPS) → EKS | Internal services |

### Load Balancing Strategy
| Traffic Type | Algorithm | Session Affinity | Health Check |
|--------------|-----------|-----------------|--------------|
| HTTP/REST | Round Robin | Cookie-based (optional) | `/health/ready` |
| gRPC | Least Request | None (stateless) | gRPC Health Check |
| WebSocket | Least Connections | IP hash (sticky) | TCP port check |
| FIX | 5-tuple hash | None | TCP port check |

### Auto Scaling Policies
| Metric | Target | Scale Out | Scale In |
|--------|--------|-----------|----------|
| CPU Utilization | 70% | +2 pods | -1 pod |
| Memory Utilization | 75% | +2 pods | -1 pod |
| Request Count/Sec | Varies/pod | +3 pods | -1 pod |
| Request Latency p99 | >Threshold | +2 pods | -1 pod |
| Schedule-based | N/A | +X pods (09:00 IST) | -X pods (15:45 IST) |

---

## API Gateway Setup {#api-gateway}

### API Gateway — Garuda Deployment
```
                    ┌──────────┐
                    │   DNS    │
                    │ Route 53 │
                    └────┬─────┘
                         │
                    ┌────▼─────┐
                    │ CloudFront│ (Caching, DDoS, SSL)
                    └────┬─────┘
                         │
                    ┌────▼─────┐
                    │    WAF   │ (OWASP rules, rate limiting)
                    └────┬─────┘
                         │
                    ┌────▼─────────────┐
                    │  ALB (Public)     │
                    │  TLS Termination  │
                    └────┬─────────────┘
                         │
              ┌──────────┼──────────┐
              ▼          ▼          ▼
        ┌─────────┐┌─────────┐┌─────────┐
        │ Garuda  ││ Garuda  ││ Garuda  │
        │ Pod-1   ││ Pod-2   ││ Pod-3   │
        └────┬────┘└────┬────┘└────┬────┘
             │          │          │
             └──────────┼──────────┘
                        │
                   ┌────▼─────┐
                   │  Kavach  │ (Auth/N)
                   └────┬─────┘
                        │
              ┌─────────┼─────────┐
              ▼         ▼         ▼
         ┌────────┐┌────────┐┌────────┐
         │Engine 1││Engine 2││Engine 3│...
         └────────┘└────────┘└────────┘
```

### API Versioning Strategy
| Version | Format | Deprecation | Sunset |
|---------|--------|-------------|--------|
| Current | `/api/v2/...` | — | — |
| Supported | `/api/v1/...` | 12 months notice | 6 months after deprecation |
| Deprecated | Header: `X-API-Deprecated: true` | Active | N/A |
| Retired | 410 Gone | — | — |

### Rate Limiting Headers
```
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 847
X-RateLimit-Reset: 1690000000
Retry-After: 60
```

---

## WebSocket Infrastructure {#websocket-infrastructure}

### WebSocket Architecture
```
Client
  │
  ▼
CloudFront (WebSocket support)
  │
  ▼
NLB (sticky sessions — IP hash)
  │
  ▼
WebSocket Gateway (K8s Deployment, min 3 pods)
  │
  ├──► Redis Pub/Sub (cross-pod message fanout)
  │
  ▼
Internal gRPC streams from engines
```

### WebSocket Streams
| Stream | Protocol | Compression | Max Connections |
|--------|----------|-------------|-----------------|
| Market Data Feed | Socket.IO | Per-message-deflate | 50K |
| Order Updates | Socket.IO | Per-message-deflate | 20K |
| Position Updates | Socket.IO | Per-message-deflate | 10K |
| Risk Alerts | Socket.IO | None (low volume) | 5K |
| Notification Stream | Socket.IO | None | 50K |

### WebSocket Scaling
| Parameter | Value |
|-----------|-------|
| Connections per Pod | 10K |
| Min Pods | 3 |
| Max Pods | 20 |
| Scale Metric | Active connections > 8K/pod |
| Heartbeat Interval | 25s |
| Reconnect Backoff | 1s, 2s, 4s, 8s, 16s (max) |

---

## Storage Architecture {#storage-architecture}

### Storage Tiers
| Tier | Technology | Performance | Cost | Use Case |
|------|------------|-------------|------|----------|
| Hot — Memory | Redis | <1ms | $$$$ | Real-time cache |
| Hot — Block | EBS gp3 / io2 | <5ms | $$$ | Databases |
| Warm — Object | S3 Standard | <50ms | $$ | Data lake, archives |
| Cold — Object | S3 Intelligent-Tiering | <100ms | $ | Long-tail data |
| Archive | S3 Glacier Deep Archive | <12hrs | ¢ | Regulatory archives |

### S3 Bucket Layout
```
algoiq-prod-data-lake/
├── market-data/
│   ├── ticks/{symbol}/{YYYY}/{MM}/{DD}/
│   ├── ohlcv/{symbol}/{YYYY}/{MM}/
│   └── orderbook/{symbol}/{YYYY}/{MM}/{DD}/
├── analytics/
│   ├── greeks/{date}/
│   ├── volsurace/{date}/
│   └── risk-metrics/{date}/
├── models/
│   ├── mlflow-artifacts/{experiment_id}/{run_id}/
│   └── model-registry/{model_name}/{version}/
├── audit/
│   ├── trading/{YYYY}/{MM}/
│   ├── risk/{YYYY}/{MM}/
│   └── system/{YYYY}/{MM}/
├── backups/
│   ├── postgresql/{YYYY-MM-DD}/
│   ├── elasticsearch/{YYYY-MM-DD}/
│   └── redis/{YYYY-MM-DD}/
├── reports/
│   ├── daily/{YYYY-MM-DD}/
│   ├── monthly/{YYYY-MM}/
│   └── compliance/{YYYY-MM-DD}/
└── configs/
    ├── terraform-state/
    └── helm-values/{env}/{YYYY-MM-DD}/
```

### Storage Performance
| Workload | Volume Type | Size | IOPS | Throughput |
|----------|-------------|------|------|------------|
| PostgreSQL Data | gp3 | 2TB | 12,000 | 500 MB/s |
| PostgreSQL WAL | io2 | 200GB | 5,000 | — |
| ClickHouse | gp3 | 500GB | 3,000 | 125 MB/s |
| Elasticsearch Hot | gp3 | 1TB | 3,000 | 125 MB/s |
| Kafka (EBS per broker) | gp3 | 500GB | 3,000 | 125 MB/s |

---

## Backup Architecture {#backup-architecture}

### Backup Matrix
| System | Method | Frequency | Retention | Storage |
|--------|--------|-----------|-----------|---------|
| PostgreSQL | RDS Automated + Manual snapshot | Daily auto, Weekly manual | 35 days auto, 1 year manual | S3 |
| PostgreSQL | pg_dump (logical) | Weekly | 3 months | S3 |
| Redis | RDB Snapshot | Hourly | 7 days | S3 + EBS |
| Elasticsearch | OpenSearch Snapshot | Daily | 30 days | S3 |
| Kafka | MirrorMaker 2 | Continuous | — | DR Kafka |
| Kubernetes etcd | EKS Automated | Continuous | — | EKS managed |
| EKS Manifests | Git (ArgoCD) | Continuous | Permanent | GitHub |
| Terraform State | S3 + DynamoDB | Per apply | Permanent (versioned) | S3 |
| Vault | Raft Snapshot | Hourly | 90 days | S3 |
| Certificates | AWS ACM | Auto-renewal | — | AWS managed |

### Backup Validation
| Check | Frequency | Owner |
|-------|-----------|-------|
| RDS snapshot restore test | Monthly | DBA |
| pg_dump restore test | Quarterly | DBA |
| Redis RDB restore test | Monthly | SRE |
| ES snapshot restore test | Quarterly | SRE |
| Full DR drill | Bi-annual | SRE + All teams |

---

## Security Zones {#security-zones}

### Zone Architecture
```
┌────────────────────────────────────────────┐
│                 ZONE 0 — Public             │
│  CDN, DNS, Public ALB (Internet-facing)     │
│  Security: WAF, Shield, Rate Limiting       │
└────────────────────┬───────────────────────┘
                     │
┌────────────────────▼───────────────────────┐
│              ZONE 1 — DMZ / Edge             │
│  API Gateway (Garuda), WebSocket Gateways   │
│  Security: mTLS, IP allow-listing           │
└────────────────────┬───────────────────────┘
                     │
┌────────────────────▼───────────────────────┐
│            ZONE 2 — Application              │
│  All engines, trading apps, business logic  │
│  Security: Istio mTLS, NetworkPolicy        │
└────────────────────┬───────────────────────┘
                     │
┌────────────────────▼───────────────────────┐
│              ZONE 3 — Data                   │
│  PostgreSQL, Redis, Kafka, ES, S3          │
│  Security: SG restrictions, IAM, KMS       │
└────────────────────┬───────────────────────┘
                     │
┌────────────────────▼───────────────────────┐
│             ZONE 4 — Secure                  │
│  Vault, HSM, Key Management                │
│  Security: Audit logging, MFA required      │
└────────────────────────────────────────────┘
```

### Zone Access Matrix
| Zone | From Zone 0 | From Zone 1 | From Zone 2 | From Zone 3 | From Zone 4 |
|------|-------------|-------------|-------------|-------------|-------------|
| Zone 0 | N/A | Allowed | Denied | Denied | Denied |
| Zone 1 | Allowed | N/A | Specific ports | Denied | Denied |
| Zone 2 | Denied | Specific ports | mTLS only | Specific ports | Specific ports |
| Zone 3 | Denied | Denied | Specific ports | N/A | Specific ports |
| Zone 4 | Denied | Denied | Denied | Denied | N/A |
| Bastion/Direct Connect | Specific | Specific | Specific | Specific | Emergency only |

---

## Environment Separation {#environment-separation}

### Environment Matrix
| Environment | AWS Account | VPC CIDR | Purpose | Data | Access |
|-------------|-------------|----------|---------|------|--------|
| Production | algoiq-prod | 10.0.0.0/16 | Live trading | Real market data, real orders | Restricted |
| UAT | algoiq-uat | 10.1.0.0/16 | Pre-production validation | Anonymized production data | Internal + Test users |
| Staging | algoiq-staging | 10.2.0.0/16 | Integration testing | Synthetic data | Dev + QA |
| Development | algoiq-dev | 10.3.0.0/16 | Active development | Synthetic data | All engineers |
| Sandbox | algoiq-sandbox | 10.4.0.0/16 | Experimentation | Synthetic data | All engineers |
| DR | algoiq-dr | 10.5.0.0/16 | Disaster recovery | Replicated from prod | SRE only |

### Environment Isolation
| Isolation Mechanism | Production | UAT | Staging | Development |
|---------------------|------------|-----|---------|-------------|
| Separate AWS Account | Yes | Yes | Shared with Staging | Shared with Dev |
| Separate VPC | Yes | Yes | Yes | Yes |
| Separate K8s Cluster | Yes | Yes | Yes | Yes (shared) |
| Separate RDS Instance | Yes | Yes | Yes | Shared |
| Separate Redis | Yes | Yes | Shared | Shared |
| Separate Kafka | Yes | Shared | Shared | Shared |
| Data Isolation | Strict | Anonymized | Synthetic | Synthetic |
| Internet Egress | Restricted | Restricted | Open | Open |
| IAM Permission Boundary | Strict | Moderate | Moderate | Lenient |

### Production-Specific Controls
| Control | Implementation |
|---------|---------------|
| MFA for Console | Required, hardware token |
| IAM Access | Break-glass only for SRE |
| K8s Access | Read-only by default; exec requires break-glass |
| Change Management | All changes via approved PR + change ticket |
| Maintenance Windows | Sun 02:00-06:00 IST only |
| Deployment | Blue/Green or Canary only |
| Rollback | Automated <5 min via ArgoCD |
| Log Access | All access logged to Chitragupta |

---

## Disaster Recovery {#disaster-recovery}

### DR Strategy
| Strategy | Scope | RTO | RPO |
|----------|-------|-----|-----|
| Pilot Light | Core trading (Surya, Vega, Rakshak) | <15 min | <1 min |
| Warm Standby | Data services (Lakshmi, PostgreSQL, Redis) | <30 min | <5 min |
| Backup & Restore | Analytics, reporting, non-critical | <4 hours | <1 hour |

### DR Site Configuration
```
GCP asia-south1 (Mumbai) — DR Region
├── VPC: 172.16.0.0/16
├── GKE Cluster (warm standby, scaled to minimum)
├── Cloud SQL PostgreSQL (cross-region read replica)
├── Memorystore Redis (standalone, populated on failover)
├── Cloud Storage (S3 cross-region replication)
├── Secret Manager (replicated secrets)
└── VPN Tunnel to AWS ap-south-1
```

### Failover Process
| Step | Action | Responsible | Duration |
|------|--------|-------------|----------|
| 1 | Detect failure (Prometheus + synthetic checks) | Monitoring | <1 min |
| 2 | Declare incident (PagerDuty) | SRE Lead | <2 min |
| 3 | Assess: failover or repair? | SRE + Engineering Lead | <5 min |
| 4 | If failover: promote DR | SRE | <10 min |
| 5 | Update DNS (Route 53 failover or manual) | SRE | <5 min |
| 6 | Validate trading connectivity | Trading Desk | <10 min |
| 7 | Resume trading operations | All | — |
| **Total RTO** | | | **<30 min** |

### Failback Process
| Step | Action | Duration |
|------|--------|----------|
| 1 | Restore primary region | Variable |
| 2 | Replicate data DR → Primary | Variable by volume |
| 3 | Validate data consistency | <30 min |
| 4 | Switch DNS back to primary | <5 min |
| 5 | Validate operations | <15 min |

---

## Capacity Planning {#capacity-planning}

### Current Capacity (Production)
| Resource | Provisioned | Peak Utilization | Headroom |
|----------|-------------|-----------------|----------|
| K8s vCPU | 300 cores | 180 (60%) | 40% |
| K8s Memory | 1200 GB | 720 GB (60%) | 40% |
| PostgreSQL Storage | 2TB | 1.2TB (60%) | 40% |
| Redis Memory | 37GB | 22GB (60%) | 40% |
| Kafka Storage | 3TB | 2TB (67%) | 33% |
| Elasticsearch Storage | 1TB | 600GB (60%) | 40% |

### Growth Forecasting
| Quarter | Expected Growth | Trigger for Scaling |
|---------|----------------|---------------------|
| Q3 2026 | +15% volume | Current headroom sufficient |
| Q4 2026 | +20% volume | Evaluate PostgreSQL sharding |
| Q1 2027 | +25% volume | Add K8s node groups, split Redis |
| Q2 2027 | +30% volume | Multi-cluster evaluation |

### Scaling Triggers
| Trigger | Threshold | Action |
|---------|-----------|--------|
| K8s CPU >70% | Sustained 15 min | Add nodes (auto) |
| RDS CPU >70% | Sustained 15 min | Upgrade instance (manual) |
| Redis Memory >75% | Sustained 15 min | Scale out shards |
| Kafka Disk >70% | Sustained 30 min | Add brokers + rebalance |
| S3 Request Rate >80% limit | Sustained 5 min | Request limit increase |

---

> **Next:** See [SecurityArchitecture.md](SecurityArchitecture.md) for security architecture.
