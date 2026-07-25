# Narad System Architecture

## 1. Overview

Narad is a distributed service mesh and secure tunneling platform designed for multi-node, multi-datacenter deployments. It provides encrypted communication channels, intelligent routing, health monitoring, and centralized management across all nodes in a cluster. The architecture follows a **Control Plane / Data Plane** separation pattern, with a central management hub (Narad Control Center) orchestrating lightweight agents (Narad Agent) deployed on every participating server.

### Key Design Principles

| Principle | Description |
|---|---|
| **Zero Trust** | Every connection is authenticated and encrypted; no implicit trust between nodes |
| **Resilience** | Graceful degradation under failure; automatic reconnection and failover |
| **Observability** | Deep metrics, tracing, and logging at every layer |
| **Pluggability** | Protocol, auth, and routing modules are swappable via interfaces |
| **Low Latency** | Optimized binary protocol with sub-millisecond routing decisions |
| **Horizontal Scale** | Control Center can be clustered; agents scale with node count |

---

## 2. High-Level Architecture

```mermaid
graph TB
    subgraph "Management Plane"
        NCC["Narad Control Center<br/>(Cluster)"]
        NCC --> DB["PostgreSQL / etcd<br/>Configuration Store"]
        NCC --> VAULT["HashiCorp Vault<br/>Secrets & Certs"]
        NCC --> DASH["Web Dashboard<br/>& API Gateway"]
        NCC --> METRICS["Prometheus / Grafana<br/>Metrics Stack"]
    end

    subgraph "Data Center A"
        subgraph "Node A1"
            AGENT1["Narad Agent"]
            APPS1["Services<br/>App A, App B"]
        end
        subgraph "Node A2"
            AGENT2["Narad Agent"]
            APPS2["Services<br/>App C"]
        end
        subgraph "Node A3"
            AGENT3["Narad Agent"]
            APPS3["Services<br/>App D, App E"]
        end
    end

    subgraph "Data Center B"
        subgraph "Node B1"
            AGENT4["Narad Agent"]
            APPS4["Services<br/>App F"]
        end
        subgraph "Node B2"
            AGENT5["Narad Agent"]
            APPS5["Services<br/>App G, App H"]
        end
    end

    NCC <-->|"Control Channel<br/>(gRPC + TLS)"| AGENT1
    NCC <-->|"Control Channel"| AGENT2
    NCC <-->|"Control Channel"| AGENT3
    NCC <-->|"Control Channel"| AGENT4
    NCC <-->|"Control Channel"| AGENT5

    AGENT1 <-->|"Data Tunnel<br/>(mTLS)"| AGENT2
    AGENT1 <-->|"Data Tunnel<br/>(mTLS)"| AGENT4
    AGENT2 <-->|"Data Tunnel"| AGENT3
    AGENT2 <-->|"Data Tunnel"| AGENT5
    AGENT4 <-->|"Data Tunnel"| AGENT5
```

---

## 3. Narad Control Center (Management Plane)

The Narad Control Center (NCC) is the **brain** of the system. It maintains global state, distributes configuration, manages identities, and provides observability.

### 3.1 Core Components

```mermaid
graph LR
    API["REST / gRPC API<br/>Port 8443"]
    AUTH["Authentication<br/>Service"]
    CONFIG["Configuration<br/>Manager"]
    ROUTE_ENG["Route<br/>Orchestrator"]
    CERT_MGR["Certificate<br/>Manager"]
    HEALTH_MON["Health<br/>Monitor"]
    EVENT_BUS["Event Bus<br/>(NATS / Kafka)"]
    SCHED["Scheduler"]
    METRICS_SVC["Metrics<br/>Aggregator"]

    API --> AUTH
    API --> CONFIG
    API --> ROUTE_ENG
    AUTH --> CERT_MGR
    CONFIG --> EVENT_BUS
    ROUTE_ENG --> EVENT_BUS
    HEALTH_MON --> EVENT_BUS
    EVENT_BUS --> METRICS_SVC
    EVENT_BUS --> SCHED
    EVENT_BUS --> CONFIG
```

### 3.2 Component Responsibilities

| Component | Responsibility |
|---|---|
| **API Gateway** | Exposes REST (port 8443) and gRPC (port 8444) endpoints for agents and operators |
| **Authentication Service** | Validates agent identities, manages tokens, enforces RBAC |
| **Configuration Manager** | Stores and versions all cluster configuration; pushes updates via event bus |
| **Route Orchestrator** | Computes optimal routing tables based on topology, health, and policy |
| **Certificate Manager** | Integrates with Vault for mTLS certificate issuance, rotation, and revocation |
| **Health Monitor** | Aggregates heartbeat data from all agents; triggers alerts on degradation |
| **Event Bus** | Pub/sub backbone (NATS or Kafka) for asynchronous communication between components |
| **Scheduler** | Runs periodic tasks: certificate rotation, route recomputation, health checks |
| **Metrics Aggregator** | Collects, processes, and stores metrics from all agents for Prometheus |

### 3.3 High Availability

The Control Center supports clustering for HA:

- **Leader Election**: Uses etcd or Raft consensus for leader election
- **Active-Passive**: One leader handles writes; followers serve reads
- **Failover**: Automatic leader failover within 5 seconds
- **Database**: PostgreSQL with streaming replication or etcd cluster
- **Session Stickiness**: Agent connections are sticky to a particular NCC node

---

## 4. Narad Agent (Data Plane)

The Narad Agent runs on **every server** that participates in the Narad mesh. It is a lightweight, low-overhead process that handles all proxy, tunneling, and routing responsibilities.

### 4.1 Agent Architecture

```mermaid
graph TB
    subgraph "Narad Agent Process"
        CTRL["Control Client<br/>(gRPC to NCC)"]
        TUNNEL["Tunnel Manager<br/>(TCP Multiplexer)"]
        ROUTER["Local Router<br/>(Routing Table)"]
        PROXY["Proxy Engine<br/>(Sidecar Proxy)"]
        HB["Heartbeat Engine"]
        METRICS["Metrics Collector"]
        CACHE["Local Cache<br/>(Routes, Config, Certs)"]
        ENCRYPT["Encryption Layer<br/>(mTLS + WireGuard)"]

        CTRL --> CACHE
        CACHE --> ROUTER
        CACHE --> ENCRYPT
        ROUTER --> TUNNEL
        ROUTER --> PROXY
        TUNNEL --> ENCRYPT
        PROXY --> ENCRYPT
        HB --> METRICS
        HB --> TUNNEL
    end

    subgraph "External"
        NCC_HOST["Narad Control Center"]
        PEER1["Peer Agent"]
        PEER2["Peer Agent"]
        LOCAL_SVC["Local Services"]
    end

    CTRL <-->|"Control Channel"| NCC_HOST
    TUNNEL <-->|"Data Tunnels"| PEER1
    TUNNEL <-->|"Data Tunnels"| PEER2
    PROXY <-->|"localhost"| LOCAL_SVC
```

### 4.2 Agent Startup Sequence

1. **Bootstrap**: Load local configuration file (`narad-agent.yaml`)
2. **Identity Load**: Read or request mTLS certificate from Vault via NCC
3. **Control Connection**: Establish gRPC channel to NCC with mutual TLS
4. **Authentication**: Present certificate; receive signed JWT token
5. **Configuration Pull**: Download routing table, peer list, policies
6. **Service Registration**: Register local services with NCC
7. **Tunnel Establishment**: Create tunnels to required peers
8. **Heartbeat Start**: Begin periodic heartbeat emissions
9. **Ready State**: Agent is ready to proxy traffic

### 4.3 Resource Footprint

| Resource | Typical Usage | Limit |
|---|---|---|
| CPU | 50-200 millicores | 1 core |
| Memory | 64-256 MB | 512 MB |
| File Descriptors | 500-5000 | 65536 |
| Disk | ~100 MB (logs, cache) | 1 GB |
| Network | Proportional to traffic | Configurable throttle |

---

## 5. Communication Flow

### 5.1 Control Plane Communication

All control traffic flows between **Agents → Control Center**:

```mermaid
sequenceDiagram
    participant A as Narad Agent
    participant NCC as Narad Control Center

    Note over A,NCC: gRPC bidirectional streaming over TLS 1.3

    A->>NCC: RegisterAgent (cert, node_info)
    NCC->>A: AgentToken (JWT)
    A->>NCC: SubscribeToConfigUpdates
    NCC->>A: FullConfigSnapshot (routes, peers, policies)
    loop Heartbeat / Health
        A->>NCC: Heartbeat (agent_status, metrics)
        NCC->>A: HeartbeatAck (config_delta, commands)
    end
    Note over NCC: Route recomputed due to topology change
    NCC->>A: ConfigDeltaPush (updated_routes, peer_changes)
    A->>NCC: AcknowledgeDelta
```

### 5.2 Data Plane Communication

Data traffic flows directly **Agent ↔ Agent**:

```mermaid
sequenceDiagram
    participant SVC_A as Service A (Node 1)
    participant AGENT1 as Agent (Node 1)
    participant AGENT2 as Agent (Node 2)
    participant SVC_B as Service B (Node 2)

    SVC_A->>AGENT1: HTTP Request (localhost:8080)
    AGENT1->>AGENT1: Route Resolution<br/>Service B → Node 2
    AGENT1->>AGENT2: Tunneled Data Frame<br/>(mTLS-encrypted)
    AGENT2->>AGENT2: Route to local Service B
    AGENT2->>SVC_B: HTTP Request (localhost:8081)
    SVC_B->>AGENT2: HTTP Response
    AGENT2->>AGENT1: Tunneled Response Frame
    AGENT1->>SVC_A: HTTP Response
```

---

## 6. Control Plane vs Data Plane

| Aspect | Control Plane | Data Plane |
|---|---|---|
| **Purpose** | Management, configuration, monitoring | Actual service-to-service traffic |
| **Topology** | Star (Agents → NCC) | Mesh (Agent ↔ Agent) |
| **Protocol** | gRPC bidirectional streaming | Custom binary tunnel protocol over TCP |
| **Encryption** | TLS 1.3 + mTLS | mTLS 1.3 + optional WireGuard |
| **Latency Tolerance** | Moderate (seconds) | Low (sub-millisecond overhead) |
| **Throughput** | Low (KB/s) | High (GB/s+ possible) |
| **Connection Type** | Persistent long-lived | Persistent long-lived |
| **Failure Impact** | Cannot push config changes | Traffic disruption |

---

## 7. Deployment Architecture

### 7.1 Single Data Center Deployment

```mermaid
graph TB
    LB["Load Balancer<br/>(HAProxy / NGINX)"]
    LB --> NCC1["NCC Node 1<br/>(Leader)"]
    LB --> NCC2["NCC Node 2<br/>(Follower)"]
    LB --> NCC3["NCC Node 3<br/>(Follower)"]

    NCC1 --> DB["PostgreSQL<br/>Primary"]
    DB --> DB_REPLICA["PostgreSQL<br/>Replica"]

    NCC1 --> VAULT["Vault<br/>Cluster"]

    subgraph "Worker Nodes"
        N1["Node 1<br/>Agent + Services"]
        N2["Node 2<br/>Agent + Services"]
        N3["Node 3<br/>Agent + Services"]
        N4["Node N<br/>Agent + Services"]
    end

    NCC1 -.->|"Control"| N1
    NCC1 -.->|"Control"| N2
    NCC1 -.->|"Control"| N3
    NCC1 -.->|"Control"| N4
```

### 7.2 Multi-Data Center Deployment

```mermaid
graph TB
    subgraph "DC-1 (us-east)"
        NCC_DC1["NCC Cluster<br/>DC-1"]
        NODES_DC1["Agent Nodes<br/>DC-1"]
    end

    subgraph "DC-2 (eu-west)"
        NCC_DC2["NCC Cluster<br/>DC-2"]
        NODES_DC2["Agent Nodes<br/>DC-2"]
    end

    subgraph "DC-3 (ap-south)"
        NCC_DC3["NCC Cluster<br/>DC-3"]
        NODES_DC3["Agent Nodes<br/>DC-3"]
    end

    NCC_DC1 <-->|"Federation<br/>(Cross-DC Sync)"| NCC_DC2
    NCC_DC2 <-->|"Federation"| NCC_DC3
    NCC_DC1 <-->|"Federation"| NCC_DC3

    NCC_DC1 -.-> NODES_DC1
    NCC_DC2 -.-> NODES_DC2
    NCC_DC3 -.-> NODES_DC3

    NODES_DC1 <-->|"Cross-DC Tunnels"| NODES_DC2
    NODES_DC2 <-->|"Cross-DC Tunnels"| NODES_DC3
```

### 7.3 Multi-Node Agent Deployment

Each worker node runs exactly **one Narad Agent** process:

```
┌─────────────────────────────────────────┐
│               Node / VM                 │
│  ┌───────────────────────────────────┐  │
│  │          Narad Agent              │  │
│  │  ┌─────────┐  ┌──────────────┐   │  │
│  │  │ Proxy   │  │ Tunnel Mgr   │   │  │
│  │  │ Engine  │  │ (mTLS)       │   │  │
│  │  └────┬────┘  └──────┬───────┘   │  │
│  │       │              │           │  │
│  └───────┼──────────────┼───────────┘  │
│          │              │              │
│  ┌───────▼──────────────▼───────────┐  │
│  │     Localhost Network Stack      │  │
│  └──────────────────────────────────┘  │
│          │          │         │        │
│  ┌───────▼──┐ ┌────▼───┐ ┌──▼──────┐  │
│  │ Service A│ │Service │ │Service C│  │
│  │  :8080   │ │B :8081 │ │ :3000   │  │
│  └──────────┘ └────────┘ └─────────┘  │
└─────────────────────────────────────────┘
```

---

## 8. Technology Stack Summary

| Layer | Technology | Purpose |
|---|---|---|
| **Language** | Rust (Agent), Go (Control Center) | Performance + safety; concurrency + ecosystem |
| **RPC Framework** | gRPC (Protobuf) | Control plane communication |
| **Serialization** | Protocol Buffers 3 | Message format for control and data |
| **Transport Security** | TLS 1.3 (rustls / Go crypto/tls) | Encryption in transit |
| **VPN/SDN** | wireguard-go (optional) | Kernel-level fast path for high throughput |
| **Database** | PostgreSQL 15+ / etcd 3.5+ | Persistent config; distributed consensus |
| **Secrets** | HashiCorp Vault | Certificate lifecycle, key storage |
| **Message Broker** | NATS / Apache Kafka | Internal event bus |
| **Metrics** | Prometheus + Grafana | Monitoring and dashboards |
| **Tracing** | OpenTelemetry | Distributed tracing |
| **Logging** | structured JSON → Loki / ELK | Centralized logging |
| **Service Mesh** | Custom Narad Proxy (inspired by Envoy/Linkerd) | Sidecar proxy |
| **Containers** | Docker / containerd | Containerized deployment |
| **Orchestration** | Kubernetes (DaemonSet for agents) | Agent lifecycle management |
| **Build** | Bazel / Cargo / Go modules | Monorepo build |
| **CI/CD** | GitHub Actions / ArgoCD | Continuous delivery |

### 8.1 Why Rust for the Agent?

- **Zero-cost abstractions**: Low CPU overhead for proxy operations
- **Memory safety**: No GC pauses, no segfaults
- **Async runtime (tokio)**: Efficient handling of thousands of concurrent tunnels
- **Small binary**: Agent binary < 30 MB statically linked
- **FFI**: Can interface with WireGuard kernel module

### 8.2 Why Go for the Control Center?

- **Fast compilation**: Quick development cycles
- **Concurrency model**: Goroutines for handling many agent connections
- **Rich ecosystem**: gRPC, database drivers, Kubernetes client libraries
- **Easy operations**: Single binary, easy to deploy

---

## 9. Component Interaction Map

```mermaid
graph LR
    subgraph "External"
        USER["Operator<br/>(CLI / Web)"]
        APP_A["Application A"]
        APP_B["Application B"]
    end

    subgraph "Narad Control Center"
        API["API Server"]
        CM["Config Manager"]
        RO["Route Orchestrator"]
        CERT["Cert Manager"]
        HM["Health Monitor"]
    end

    subgraph "Node 1"
        AG1["Agent 1"]
        APP1["App 1"]
    end

    subgraph "Node 2"
        AG2["Agent 2"]
        APP2["App 2"]
    end

    USER -->|"Configure"| API
    API --> CM
    API --> RO
    API --> CERT

    CM -->|"Push Config"| AG1
    CM -->|"Push Config"| AG2
    CERT -->|"Issue Certs"| AG1
    CERT -->|"Issue Certs"| AG2
    RO -->|"Push Routes"| AG1
    RO -->|"Push Routes"| AG2

    AG1 -->|"Heartbeat"| HM
    AG2 -->|"Heartbeat"| HM

    APP1 -->|"localhost"| AG1
    AG1 -->|"Tunnel"| AG2
    AG2 -->|"localhost"| APP2
```

---

## 10. Deployment Models

### 10.1 Kubernetes (DaemonSet)

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: narad-agent
  namespace: narad-system
spec:
  selector:
    matchLabels:
      app: narad-agent
  template:
    metadata:
      labels:
        app: narad-agent
    spec:
      hostNetwork: true
      containers:
      - name: narad-agent
        image: narad/agent:latest
        ports:
        - containerPort: 9001  # Control
        - containerPort: 9002  # Data
        volumeMounts:
        - name: narad-config
          mountPath: /etc/narad
        - name: narad-certs
          mountPath: /var/lib/narad/certs
      volumes:
      - name: narad-config
        configMap:
          name: narad-agent-config
      - name: narad-certs
        secret:
          secretName: narad-agent-certs
```

### 10.2 Bare Metal / VM

```bash
# Systemd unit file for Linux VMs
[Unit]
Description=Narad Agent
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/narad-agent --config /etc/narad/agent.yaml
Restart=always
RestartSec=5
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
```

---

## 11. Scaling Characteristics

| Dimension | Scaling Approach | Limit |
|---|---|---|
| **Agents per NCC** | Vertical (larger instances) + sharding | ~10,000 agents per NCC node |
| **Concurrent Tunnels** | tokio async I/O | ~50,000 tunnels per agent |
| **Control Center** | Horizontal (Raft cluster) | 3-7 nodes recommended |
| **Throughput per Tunnel** | WireGuard kernel bypass (optional) | 10+ Gbps |
| **Configuration Updates** | Event-driven push with batching | < 1s propagation |
| **Metrics** | Sampling + aggregation | 100K metrics/sec per NCC |

---

## 12. Failure Modes and Recovery

| Failure | Impact | Recovery |
|---|---|---|
| **Agent crash** | Node drops off mesh | Agent restarts, re-registers, re-establishes tunnels |
| **NCC leader crash** | No config updates possible | Follower promoted to leader within 5s |
| **NCC cluster down** | Agents use cached config | Agents operate independently with stale config |
| **Data tunnel broken** | Services unreachable | Reconnection with exponential backoff; failover routes |
| **Vault unavailable** | No new certs issued | Agents use cached certs; NCC queues cert requests |
| **Network partition** | Split brain possible | Raft majority required; minority partition agents operate stale |
