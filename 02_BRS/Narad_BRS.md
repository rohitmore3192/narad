# Business Requirements Specification (BRS)

# Project Name

**Narad – Universal Connectivity & Communication Platform**

**Version:** 1.0
**Prepared By:** Darshan Parekh
**Organization:** Algo IQ Software Solutions Pvt. Ltd.

---

# 1. Executive Summary

Narad is a centralized communication, connectivity, monitoring, orchestration, and security platform that acts as the communication backbone of the complete Algo IQ ecosystem.

Instead of creating direct API integrations between every application and server, every server will run a Narad Agent that securely communicates with other Narad Agents through persistent encrypted tunnels.

Narad will become the Single Source of Connectivity (SSOC) for all applications, APIs, engines, databases, AI agents, and external services.

The primary objectives are:

- Eliminate point-to-point integrations.
- Reduce operational complexity.
- Achieve ultra-low latency suitable for financial trading.
- Provide centralized monitoring and management.
- Automatically recover failed connections.
- Generate intelligent RCA reports.
- Maintain documentation of all infrastructure components.
- Support future scalability without changing application code.

---

# 2. Business Objectives

The platform must:

- Connect every Algo IQ server securely.
- Connect all internal software.
- Connect third-party software.
- Connect APIs.
- Connect WebSockets.
- Connect databases where required.
- Monitor every communication.
- Automatically detect failures.
- Automatically reconnect.
- Generate Root Cause Analysis.
- Maintain knowledge base and documentation.
- Provide enterprise-grade security.
- Maintain 99.99% uptime.
- Maintain minimal communication latency.

---

# 3. Existing Problem

Current architecture requires multiple independent integrations.

**Example**

- TalkDelta → OMS
- TalkDelta → Surya
- TalkDelta → Ganesh
- TalkDelta → Lakshmi
- Surya → Vega
- Surya → TalkOffice
- Lakshmi → AI

Every new application requires multiple new integrations.

Problems include:

- Duplicate code
- Difficult maintenance
- Configuration scattered across applications
- Security managed separately
- Difficult monitoring
- No centralized logging
- Difficult troubleshooting
- No unified dashboard
- High operational cost

---

# 4. Proposed Solution

Every server will install a Narad Agent.

Applications will never communicate directly.

```
Application
    ↓
Local Narad
    ↓
Secure Tunnel
    ↓
Remote Narad
    ↓
Destination Application
```

This creates one standardized communication layer.

---

# 5. Scope

Narad will manage:

- Servers
- Applications
- APIs
- WebSockets
- gRPC Services
- Kafka Topics
- NATS Subjects (optional)
- TCP Connections
- UDP Connections
- Databases (where applicable)
- File Synchronization
- AI Agents
- Internal Engines
- Third-party Integrations
- Authentication
- Encryption
- Monitoring
- Documentation
- Logging
- RCA
- Alerts
- Performance Analytics

---

# 6. Major Modules

## 6.1 Dashboard

**Purpose:** Provide complete ecosystem visibility.

**Display:**

- Connected servers
- Online servers
- Offline servers
- Applications
- Active connections
- Failed connections
- Average latency
- CPU
- RAM
- Disk
- Network
- Traffic
- Alerts
- Recent incidents
- System health score

## 6.2 Server Registry

Maintain inventory of every server.

**Fields:**

- Server Name
- Server ID
- Environment (Production/Test/UAT)
- Location
- Public IP
- Private IP
- Operating System
- CPU
- RAM
- Storage
- Owner
- Department
- Narad Version
- Last Updated
- Status

## 6.3 Software Registry

Every installed software shall be registered.

**Information:**

- Software Name
- Version
- Description
- Owner
- API Port
- WebSocket Port
- Database
- Dependencies
- Installation Path
- Start Command
- Stop Command
- Restart Command
- Health URL
- Documentation
- Logs
- Current Status

## 6.4 API Registry

Maintain complete API catalog.

**Information:**

- API Name
- Base URL
- HTTP Method
- Authentication
- Headers
- Timeout
- Retry Policy
- Version
- OpenAPI Specification
- Average Response Time
- Availability
- Error Rate
- Consumer Applications
- Provider Applications

## 6.5 Connection Manager

Centralized management of all communication links.

**Connection Types:**

- REST
- WebSocket
- gRPC
- TCP
- UDP
- Kafka
- NATS
- RabbitMQ
- FIX Protocol
- Custom Protocol

**Configuration:**

- Source
- Destination
- Protocol
- Port
- Authentication
- Compression
- Encryption
- Retry
- Timeout
- Priority
- Heartbeat
- Bandwidth Limit

## 6.6 Tunnel Engine

Narad Agents communicate through persistent encrypted tunnels.

**Responsibilities:**

- Connection establishment
- Session management
- Multiplexing
- Compression
- Encryption
- Packet validation
- Automatic recovery

**Supported security:**

- TLS
- Mutual TLS
- JWT
- OAuth2
- API Keys
- Certificates

## 6.7 Authentication Engine

Connection allowed only after:

- Identity verification
- Certificate validation
- API key validation
- Secret verification
- Role validation
- Version compatibility
- Time synchronization

## 6.8 Service Discovery

Narad automatically discovers available services.

**Examples:**

- TalkDelta API
- Surya API
- Ganesh Feed
- OMS
- Risk Engine
- Database
- AI Services

Applications never store destination IP addresses. Only service names.

## 6.9 Routing Engine

Automatically routes requests.

**Capabilities:**

- Intelligent routing
- Load balancing
- Priority routing
- Failover routing
- Backup routing
- Geographic routing

## 6.10 Health Monitoring

Continuously monitor:

- CPU
- RAM
- Disk
- Network
- API Health
- WebSocket Status
- Queue Length
- Packet Loss
- Thread Count
- Response Time
- Heartbeat
- Latency

## 6.11 Self Healing Engine

**Automatic actions:**

- Reconnect
- Restart Service
- Switch Backup Server
- Switch Backup API
- Replay Pending Messages
- Notify Team
- Generate RCA

## 6.12 Alert Engine

**Support:**

- Email
- WhatsApp
- Telegram
- Slack
- Microsoft Teams
- SMS
- Desktop Notification

**Alert priorities:**

- Critical
- High
- Medium
- Low

## 6.13 RCA Engine

**Automatically generate:**

- Incident Summary
- Timeline
- Affected Systems
- Affected APIs
- Affected Applications
- Root Cause
- Recommended Action
- Preventive Action
- Resolution Time

## 6.14 Documentation Module

**Maintain:**

- Server Documentation
- Software Documentation
- API Documentation
- Runbooks
- Deployment Guide
- Recovery Guide
- Known Issues
- FAQ
- Architecture Diagrams
- Dependencies
- Ports
- Firewall Rules
- Certificates
- Version History
- Change Log

## 6.15 Knowledge Base

Searchable repository.

**Contains:**

- Guides
- Troubleshooting
- API References
- Server Information
- SOP
- Incident Reports
- Best Practices

## 6.16 AI Assistant

**Capabilities:**

- Answer: Why is Server A disconnected?
- Show API latency.
- Show failed APIs.
- Generate RCA.
- Recommend optimization.
- Find certificate expiry.
- List offline applications.

---

# 7. User Interface

- Dashboard
- Topology Explorer
- Connection Explorer
- Server Explorer
- Software Explorer
- API Explorer
- Logs
- Alerts
- Knowledge Base
- Settings
- Reports
- Audit

---

# 8. Topology Explorer

Visual drag-and-drop architecture.

**Nodes:**

- Servers
- Applications
- Databases
- External APIs
- AI Agents

**Connections Features:**

- Zoom
- Pan
- Search
- Filter
- Dependency View
- Impact Analysis

---

# 9. Add Server Workflow

1. Click Add Server (+)
2. Enter Server Details
3. Operating System
4. Hardware
5. Environment
6. Authentication
7. Certificates
8. Applications
9. Owner
10. Save → Automatically registered.

---

# 10. Add Connection Workflow

1. Click Add Connection (+)
2. Select Source
3. Destination
4. Protocol
5. Authentication
6. Heartbeat
7. Retry
8. Compression
9. Encryption
10. Monitoring Rules
11. Alert Rules
12. Save → Tunnel automatically created.

---

# 11. Security Requirements

- Zero Trust Architecture
- Mutual TLS
- JWT
- API Keys
- Certificate Authentication
- Role Based Access Control
- Encrypted Secrets
- Audit Logs
- IP Whitelisting
- Certificate Rotation
- Session Management

---

# 12. Performance Requirements

| Metric | Target |
|--------|--------|
| Availability | 99.99% |
| Connection Establishment | Less than 2 seconds |
| Automatic Recovery | Less than 5 seconds |
| Heartbeat | 250–500 milliseconds |
| Internal Communication | Below 5ms where infrastructure permits |
| High Throughput | Thousands of concurrent logical channels |

---

# 13. Logging

Maintain:

- Connection Logs
- Authentication Logs
- Security Logs
- API Logs
- Performance Logs
- System Logs
- Audit Logs
- Change Logs

---

# 14. Reports

- Daily Health Report
- Weekly Performance Report
- Monthly Availability Report
- Connection Report
- Latency Report
- API Usage Report
- Incident Report
- RCA Report
- Capacity Report
- Security Audit Report

---

# 15. External Technology Integration

Narad should integrate with proven enterprise technologies rather than replacing them.

**Recommended integrations:**

- Envoy Proxy
- gRPC
- Apache Kafka
- NATS JetStream
- HashiCorp Vault
- Prometheus
- Grafana
- Loki
- OpenTelemetry
- Jaeger
- Consul
- cert-manager
- PostgreSQL
- Redis

Narad remains the orchestration, configuration, security, monitoring, and management layer above these components.

---

# 16. Future Roadmap

**Phase 1:**
- Server Registry
- Software Registry
- API Registry
- Connection Manager
- Dashboard

**Phase 2:**
- Secure Tunnel
- Monitoring
- Alerts
- Auto Reconnect

**Phase 3:**
- Documentation
- Knowledge Base
- AI Assistant
- RCA

**Phase 4:**
- High Availability
- Multi-Data Center Support
- Disaster Recovery
- Predictive Analytics
- AI-based Failure Prediction

---

# 17. Success Criteria

The project will be considered successful when:

- Every Algo IQ server communicates only through Narad.
- All APIs are centrally managed.
- All software is discoverable and documented.
- All communication is encrypted and authenticated.
- Failures recover automatically wherever possible.
- Complete monitoring is available through one dashboard.
- RCA reports are generated automatically.
- New applications can be onboarded with minimal configuration.
- The platform scales cleanly as new engines, servers, and products are added.

---

# 18. Expected Business Benefits

- Single communication platform for the entire Algo IQ ecosystem.
- Simplified onboarding of new servers and software.
- Lower maintenance and operational costs.
- Reduced downtime through self-healing capabilities.
- Faster troubleshooting with centralized logs and RCA.
- Enterprise-grade security and compliance.
- Improved scalability for future products and AI services.
- Consistent operational visibility across all environments.
- Reliable low-latency communication suitable for financial trading systems.
