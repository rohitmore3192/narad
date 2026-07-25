# Narad Universal Integration Framework

## Supporting EXE Applications, Engines, APIs and Distributed Servers

---

# Objective

Narad is designed as a **Universal Communication & Connectivity Platform** for distributed enterprise systems.

Unlike traditional API Gateways, Narad must support **multiple application types** because the Algo IQ ecosystem contains a mix of:

- Windows EXE applications
- Windows Services
- Linux Services
- Internal Engines
- REST APIs
- WebSocket APIs
- Databases
- AI Engines
- Message Brokers
- Third-party Applications

Narad should provide a **single communication layer** for all of them.

The application should never worry about IP addresses, ports, certificates, retries, reconnections or remote server locations.

Narad becomes responsible for all communication.

---

# Universal Connectivity Architecture

```
                NARAD PLATFORM

         Universal Connectivity Layer

 ┌────────────┬────────────┬────────────┬────────────┐
 │            │            │            │
EXE       Engine/API    Database    External System
 │            │            │            │
 └────────────┴────────────┴────────────┘
              │
        Narad Local Agent
              │
     Secure Persistent Tunnel
              │
        Narad Remote Agent
              │
 Destination Service / Engine / API
```

Every software component communicates only with its **local Narad Agent**.

---

# Why This Architecture?

Today, desktop applications like TalkDelta and Vega directly store:

- Remote Server IP
- Port Number
- API URLs
- Authentication Keys
- Retry Logic
- Timeout Logic
- Reconnection Logic

This creates:

- Tight coupling
- Difficult maintenance
- Configuration duplication
- Security risks
- High operational effort

Narad removes all these responsibilities from the application.

Applications simply request:

> "Connect me to Ganesh."

Narad discovers where Ganesh is running, authenticates the connection, creates the secure tunnel, monitors the communication, and reconnects automatically if required.

---

# Supported Application Types

Narad should support the following runtime types.

### Windows EXE

Examples:
- TalkDelta.exe
- Vega.exe
- TalkOffice.exe

### Windows Service

Examples:
- Feed Service
- Order Service
- Monitoring Service

### Linux Service

Examples:
- Ganesh Engine
- Lakshmi Engine
- Surya Engine
- OMS
- RMS

### Container

- Docker
- Kubernetes Pods

### REST API

- HTTP
- HTTPS

### WebSocket

- Real-Time Streaming APIs

### Databases

- PostgreSQL
- SQL Server
- MySQL
- SQLite
- Redis

### AI Services

- Local LLM
- Cloud AI
- Python AI Engines

### Custom Applications

Any future software using Narad SDK.

---

# Windows EXE Integration

This is one of the most important features of Narad.

Products like:
- TalkDelta
- Vega
- TalkOffice

are Windows desktop applications.

These applications should **never communicate directly with remote servers.**

Instead,

```
TalkDelta.exe
        │
 Narad Bridge SDK
        │
 Narad Local Agent
        │
 Secure Tunnel
        │
 Narad Remote Agent
        │
 Ganesh / Lakshmi / OMS
```

The EXE only communicates with the local Narad Agent.

Everything else is managed by Narad.

---

# Communication Methods

Narad should support multiple communication adapters.

## REST Adapter

If the application exposes a local REST API,

Narad connects using:

```
http://localhost:5000
```

## WebSocket Adapter

For real-time communication.

Example:

```
ws://localhost:7001
```

## Named Pipe Adapter

Recommended for Windows.

Benefits:
- Very low latency
- Secure local communication
- Minimal overhead

Ideal for:
- TalkDelta
- Vega

## Shared Memory Adapter

Highest performance.

Recommended for:
- Market Feed
- Greeks
- Live Positions
- Order Book
- Tick Data

## TCP Socket Adapter

For legacy applications.

Example:

```
127.0.0.1:9000
```

## DLL Bridge Adapter

Future enhancement.

Applications load:

```
NaradBridge.dll
```

This provides:
- Direct communication
- Lowest latency
- Native integration
- Automatic monitoring

Ideal for C++ desktop products.

---

# Narad Bridge SDK

Narad should provide SDKs for different technologies.

Examples:
- NaradBridge.CPP
- NaradBridge.NET
- NaradBridge.Java
- NaradBridge.Python
- NaradBridge.Node
- NaradBridge.Go

The SDK automatically provides:

- Registration
- Authentication
- Heartbeat
- Service Discovery
- Secure Communication
- Request/Response APIs
- Publish/Subscribe Messaging
- Metrics Collection
- Logging
- Automatic Reconnection

Developers should not write networking code repeatedly.

---

# Service Registration

Every application registers itself with Narad.

Example:

| Field | Value |
|---|---|
| Service Name | TalkDelta |
| Type | Windows EXE |
| Version | 2.5.1 |
| Owner | Algo IQ |
| Location | C:\Program Files\TalkDelta |
| Communication | Named Pipe |
| Health Endpoint | Enabled |
| Documentation | TalkDelta.md |
| Dependencies | Ganesh, Lakshmi, OMS, Redis, PostgreSQL |

---

# Connection Management

Narad manages all communication.

Instead of:

```
TalkDelta → Ganesh → Lakshmi → OMS
```

the architecture becomes:

```
TalkDelta → Narad → Ganesh → Narad → Lakshmi → Narad → OMS
```

Applications are isolated from infrastructure changes.

---

# Dynamic Service Discovery

Applications request services by logical name.

Example:

```
Request: Ganesh
```

Narad resolves:
- Current Server
- Current IP
- Current Port
- Current Version
- Current Health
- Current Route

If Ganesh moves to another server, no application changes are required.

---

# Process Monitoring

Narad continuously monitors desktop applications.

Example — TalkDelta.exe:

| Metric | Value |
|---|---|
| Status | Running |
| CPU Usage | — |
| Memory Usage | — |
| Thread Count | — |
| Handle Count | — |
| Crash Count | — |
| Restart Count | — |
| Response Time | — |
| Heartbeat | — |
| Version | — |
| Build Number | — |

---

# Health Monitoring

Narad periodically verifies:

- Process Running
- API Available
- Memory Consumption
- CPU Usage
- Response Time
- Heartbeat
- Queue Size
- Error Count
- Log Errors

---

# Product Dependency Mapping

Narad automatically documents relationships.

Example:

TalkDelta requires:
- Ganesh
- Lakshmi
- TalkOptions
- Vega
- Redis
- PostgreSQL

Every dependency becomes visible inside the dashboard.

---

# Visual Dependency Explorer

```
TalkDelta
├── Ganesh
├── Lakshmi
├── Vega
├── OMS
├── PostgreSQL
├── Redis
└── Narad
```

Selecting any component displays:
- Description
- Purpose
- Owner
- Version
- Server
- Health
- Active Connections
- Logs
- Documentation
- Restart Option

---

# Narad Universal Integration Model

Narad should treat every integration as one of these categories:

```
                NARAD

          Universal Connector

 ┌──────────┬──────────┬──────────┐

 EXE       Service      API
```

This allows Narad to connect to **desktop software, Windows services, Linux services, APIs, databases, and engines** through one platform.

---

## 1. EXE Connector (Very Important)

Example:
- TalkDelta.exe
- Vega.exe
- TalkOffice.exe
- Risk.exe

Narad should install a **Local Agent** on the same Windows machine.

```
TalkDelta.exe
      │
IPC
      │
Narad Local Agent
      │
Tunnel
      │
Remote Narad
```

The EXE never communicates directly outside.

Narad becomes its communication gateway.

### How can EXE communicate?

Narad should support multiple adapters:

| Adapter | Protocol | Use Case |
|---|---|---|
| Local REST API | `http://localhost:5000` | TalkDelta local API |
| Local WebSocket | `ws://localhost:7001` | Real-time streaming |
| Named Pipes | Windows IPC | Very fast, perfect for Windows |
| Shared Memory | Memory-mapped file | Lowest latency (Market Feed, Greeks, Positions) |
| Local TCP | `127.0.0.1:9000` | Legacy apps |
| DLL Plugin | `NaradBridge.dll` | Embedded, very fast (future) |

### Vega Example

```
Vega.exe
↓
Narad Bridge
↓
Narad Agent
↓
Tunnel
↓
OMS Server
```

No external IP knowledge inside Vega.

### TalkDelta Example

TalkDelta requires:
- Ganesh
- Lakshmi
- TalkOptions
- OMS
- Risk Engine
- Redis
- PostgreSQL

**Today:** TalkDelta stores IPs, Ports, URLs

**Instead:** TalkDelta only knows:

```
Narad Local → Service: Ganesh
```

Narad resolves everything.

### Narad Adapter

Every software gets an adapter:

- TalkDelta Adapter
- Vega Adapter
- Ganesh Adapter
- Lakshmi Adapter
- OMS Adapter
- Redis Adapter
- FIX Adapter

Adapter converts:

```
Software Language → Narad Protocol
```

### Connection Screen (Add Software)

When adding software:

```
Application Type:
○ Windows EXE
○ Windows Service
○ Linux Service
○ Docker
○ API
○ Database
○ AI Agent
○ Custom
```

If EXE selected, show:

| Field | Description |
|---|---|
| Executable | Path to .exe |
| Location | Install directory |
| Version | Software version |
| Company | Vendor |
| Running | Current status |
| Auto Start | Launch on boot |
| Restart | Auto-restart policy |
| Process Name | e.g. TalkDelta.exe |
| PID | Process ID |
| Arguments | Command line args |
| Working Folder | Working directory |
| Log Folder | Log output path |

Communication selection:

```
○ REST
○ WebSocket
○ Named Pipe
○ Shared Memory
○ TCP
○ DLL
○ COM
○ File
○ Custom
```

---

## Narad Process Monitor

Narad continuously checks:

| Metric | Value |
|---|---|
| TalkDelta.exe | Running |
| CPU | — |
| Memory | — |
| Handle Count | — |
| Threads | — |
| Crash Count | — |
| Restart Count | — |
| Response Time | — |

### Health Check for EXE

```
Running: YES
  ↓
Ping Local API
  ↓
Check Process
  ↓
Heartbeat
  ↓
Logs
  ↓
Healthy
```

---

## Remote Communication

```
TalkDelta
↓
Narad Local
↓
Tunnel
↓
Narad Remote
↓
Ganesh
```

TalkDelta never needs:
- Remote IP
- Port
- Certificate
- JWT
- Retry
- Reconnect

Narad manages all of it.

---

## Product Dependency

Narad automatically documents:

```
TalkDelta
Needs:
  Ganesh
  Lakshmi
  TalkOptions
  OMS
  Redis
  SQL
  Narad
```

Everything becomes visual.

### Dynamic Dependency Graph

```
TalkDelta
├── Ganesh
├── Lakshmi
├── TalkOptions
├── Vega
├── Redis
├── PostgreSQL
└── Narad
```

Click **Ganesh** shows:

| Property | Value |
|---|---|
| Server | — |
| Version | — |
| Latency | — |
| Owner | — |
| Connections | — |
| Health | — |
| Logs | — |
| Restart | — |

---

# Why Use a Tunnel Instead of Direct APIs?

**Without Narad:**

```
TalkDelta ───── OMS
      │          │
      │          │
      ▼          ▼
Ganesh ───── Lakshmi
      │          │
      ▼          ▼
Surya ───── Vega
```

- Many point-to-point integrations
- Every application stores IPs and credentials
- Duplicate retry logic
- Difficult monitoring
- Configuration spread across systems

**With Narad:**

```
TalkDelta
      │
Ganesh
      │
Surya
      │
────────────
 Narad Agent
────────────
      ║
 Secure Persistent Tunnel
      ║
────────────
 Narad Agent
────────────
      │
Lakshmi
      │
OMS
      │
Vega
```

Each application communicates only with its **local Narad Agent**.

---

# Benefits of Persistent Tunneling

## 1. Persistent Connection
- No repeated TCP/TLS handshakes
- Faster communication
- Lower CPU overhead
- Reduced latency spikes
- Better throughput

## 2. Secure Communication
Every tunnel can enforce:
- Mutual TLS (mTLS)
- Certificate validation
- API keys
- JWT authentication
- Digital signatures
- AES-256 encryption
- IP allowlists

## 3. Lower Operational Complexity
```
Application → Local Narad → Tunnel → Remote Narad → Destination Service
```

Centralizes routing, authentication, retries, and monitoring.

## 4. Automatic Recovery
- Detect heartbeat failure
- Attempt reconnect
- Retry using policy
- Replay queued messages (where appropriate)
- Notify operators
- Generate RCA

## 5. Unified Monitoring
Narad can continuously track:
- Latency
- Jitter
- Packet loss
- Queue length
- Throughput
- Availability
- Certificate expiry
- API response time
- Connection health

## 6. Service Discovery
Applications request a service by name rather than IP/port.

```
Service = Ganesh
```

Narad resolves: Current host, Port, Protocol, Active instance, Health status.

If Ganesh moves to another server, clients do not change.

## 7. Centralized Security
Narad becomes the single enforcement point for:
- Authentication
- Authorization
- Certificates
- Secret management
- Audit logging

## 8. Standardized Communication
Narad can support: REST, WebSocket, gRPC, TCP, UDP, Kafka, NATS, FIX, Custom binary protocols.

Applications use a consistent model regardless of protocol.

---

# Business Benefits

- Faster onboarding of new products and services.
- Reduced maintenance effort.
- Easier troubleshooting.
- Better operational visibility.
- Consistent security controls.
- Simplified scaling across multiple servers.

---

# SWOT Analysis

| Strengths | Weaknesses |
|---|---|
| Single communication backbone | Significant initial engineering effort |
| Centralized security and governance | Requires careful high-availability design |
| Unified monitoring and RCA | Additional operational component to maintain |
| Modular and extensible architecture | Poor implementation could add latency |
| Easier onboarding of new services | Team needs to learn the Narad platform |
| Self-healing and automatic recovery | Strong testing required for production readiness |

| Opportunities | Threats |
|---|---|
| Productize Narad for brokers, banks, and fintech firms | Existing enterprise platforms (service meshes, API gateways) solve parts of the problem |
| Standardize connectivity across all Algo IQ products | Security vulnerabilities could affect many services if not addressed |
| Marketplace for reusable connectors | Misconfiguration could cause routing failures |
| AI-driven diagnostics and predictive maintenance | Very high availability expectations in financial systems |
| Multi-tenant enterprise deployments | Vendor solutions may already exist in customer environments |

---

# Risks and Mitigation

| Risk | Mitigation |
|---|---|
| Single point of failure | Deploy Narad Agents in redundant pairs and design the Control Center for high availability |
| Performance degradation | Use asynchronous I/O, connection pooling, persistent tunnels, and benchmark every release |
| Certificate expiration | Automatic certificate monitoring, alerts, and rotation workflows |
| Configuration errors | Version-controlled configuration, approval workflow, and rollback support |
| Message loss | Acknowledgements, retries, durable queues where appropriate, and configurable delivery guarantees |
| Debugging complexity | Distributed tracing, correlation IDs, centralized logs, and automated RCA |

---

# Comparison with Direct Integrations

| Feature | Direct Integration | Narad |
|---|---|---|
| Security | Per application | Centralized |
| Monitoring | Distributed | Unified |
| Retry Logic | Reimplemented everywhere | Shared platform capability |
| Configuration | Hardcoded or duplicated | Central registry |
| Service Discovery | Manual | Automatic |
| Documentation | Often inconsistent | Built into the platform |
| Scalability | Becomes increasingly complex | Designed to grow systematically |
| Operations | Difficult to coordinate | Single operational view |

---

# Strategic Positioning

Narad should **not** be positioned as "another API gateway" or "another message broker."

Its value proposition is broader:

- **Communication Platform** — Connects heterogeneous systems and protocols.
- **Connectivity Management Platform** — Maintains the inventory of servers, services, APIs, and relationships.
- **Operational Intelligence Platform** — Provides monitoring, alerts, diagnostics, and RCA.
- **Knowledge Platform** — Maintains documentation, runbooks, dependencies, and configuration history alongside the live environment.

This combination is what differentiates Narad. Rather than replacing specialized technologies such as Kafka, NATS, gRPC, or Envoy, Narad orchestrates them under a single operational and governance layer, making it easier to build, operate, and troubleshoot complex distributed financial systems.

---

# Conclusion

Narad should not be viewed as an API Gateway or a Message Broker.

Narad is a **Universal Enterprise Connectivity Platform** that abstracts communication from applications.

Whether the component is a Windows EXE like TalkDelta, a Linux engine like Ganesh, a REST API, a database, or an AI service, every component connects through Narad using a common communication model.

This allows all current and future Algo IQ products to communicate securely, efficiently, and consistently while keeping the applications themselves lightweight, modular, and independent of the underlying infrastructure.
