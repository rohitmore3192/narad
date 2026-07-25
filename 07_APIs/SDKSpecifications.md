# Narad Bridge SDK Specifications

## Document Information

| Field | Value |
|---|---|
| Document Type | SDK Specifications |
| Version | v1.0.0 |
| Status | Review |
| Owner | Tech Lead |
| Last Updated | 2026-07-18 |

---

## 1. Overview

Narad Bridge SDKs enable applications to connect to services through Narad by name, without hardcoding IP addresses, ports, or connection strings. Applications call `narad.connect("service-name")` and the SDK handles discovery, routing, authentication, and connection management.

### 1.1 Supported Languages

| Language | Priority | Status | Use Case |
|---|---|---|---|
| **Go** | Must | Spec complete | Primary — NCC backend, Go microservices |
| **Python** | Should | Spec complete | Data/AI services, analytics |
| **Node.js/TypeScript** | Should | Spec complete | Web services, API servers |
| **Java** | Should | Spec complete | Enterprise applications, Spring Boot |
| **C++** | Could | Spec defined | Low-latency trading systems |
| **.NET** | Could | Spec defined | Windows desktop applications |

---

## 2. Common SDK API

All SDKs expose the same conceptual API:

```
// Lifecycle
narad.init(config)
narad.connect(serviceName) → Connection
narad.close()

// Service Discovery
narad.discover(serviceName) → ServiceInfo
narad.listServices(filter) → [ServiceInfo]

// Connection Management
connection.send(data)
connection.receive() → data
connection.health() → HealthStatus
connection.close()

// Event Handlers
narad.on('connected', callback)
narad.on('disconnected', callback)
narad.on('error', callback)
narad.on('service.discovered', callback)
narad.on('service.lost', callback)
```

---

## 3. Go SDK

### 3.1 Installation

```bash
go get github.com/algoiq/narad-bridge-go
```

### 3.2 API Reference

```go
package narad

import (
    "context"
    "time"
)

// Config holds SDK configuration
type Config struct {
    NCCAddress      string        // narad-cc.algoiq.com:8443
    ServiceName     string        // This service's name for registration
    TLS             TLSConfig
    HeartbeatInterval time.Duration // default: 250ms
    ReconnectBackoff  []time.Duration
    Logger          Logger
}

type TLSConfig struct {
    CertFile string
    KeyFile  string
    CAFile   string
    InsecureSkipVerify bool
}

// Client is the main Narad SDK client
type Client struct { /* ... */ }

// NewClient creates a new Narad client
func NewClient(cfg Config) (*Client, error)

// Connect resolves a service by name and returns a connection
func (c *Client) Connect(ctx context.Context, serviceName string) (*Connection, error)

// ConnectWithOptions allows protocol/load-balancing overrides
func (c *Client) ConnectWithOptions(ctx context.Context, serviceName string, opts ConnectOptions) (*Connection, error)

type ConnectOptions struct {
    Protocol        string  // tcp, http, grpc
    LoadBalancer    string  // round_robin, least_conn, consistent_hash
    Timeout         time.Duration
    RetryAttempts   int
    Tags            map[string]string
}

// Discover returns service metadata without connecting
func (c *Client) Discover(ctx context.Context, serviceName string) (*ServiceInfo, error)

// ListServices returns services matching a filter
func (c *Client) ListServices(ctx context.Context, filter ServiceFilter) ([]*ServiceInfo, error)

// Register this service with Narad (for service providers)
func (c *Client) Register(ctx context.Context, info ServiceInfo) error

// Deregister removes this service from Narad
func (c *Client) Deregister(ctx context.Context) error

// Close gracefully shuts down the client
func (c *Client) Close() error

// On registers an event handler
func (c *Client) On(event string, handler EventHandler)

// Connection represents a connection to a remote service
type Connection struct { /* ... */ }

func (conn *Connection) Send(data []byte) error
func (conn *Connection) Receive(ctx context.Context) ([]byte, error)
func (conn *Connection) Stream(ctx context.Context) (<-chan []byte, <-chan error)
func (conn *Connection) Health() HealthStatus
func (conn *Connection) Close() error

type HealthStatus struct {
    Status      string  // healthy, degraded, unhealthy
    LatencyMs   float64
    Since       time.Time
}
```

### 3.3 Usage Example

```go
package main

import (
    "context"
    "log"
    narad "github.com/algoiq/narad-bridge-go"
)

func main() {
    client, err := narad.NewClient(narad.Config{
        NCCAddress: "narad-cc.algoiq.com:8443",
        ServiceName: "my-order-service",
        TLS: narad.TLSConfig{
            CertFile: "/etc/narad/client.crt",
            KeyFile:  "/etc/narad/client.key",
            CAFile:   "/etc/narad/ca.crt",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Register this service
    client.Register(context.Background(), narad.ServiceInfo{
        Name:    "order-service",
        Version: "1.2.0",
        Port:    8080,
        HealthURL: "http://localhost:8080/health",
    })

    // Connect to another service by name
    conn, err := client.Connect(context.Background(), "payment-gateway")
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    // Send data
    conn.Send([]byte(`{"order_id": "123", "amount": 99.99}`))

    // Receive response
    resp, _ := conn.Receive(context.Background())
    log.Printf("Response: %s", resp)
}
```

---

## 4. Python SDK

### 4.1 Installation

```bash
pip install narad-bridge
```

### 4.2 API Reference

```python
from narad_bridge import NaradClient, Connection, ServiceInfo, HealthStatus
from typing import Optional, List, Callable
import asyncio

class NaradClient:
    def __init__(self,
        ncc_address: str,
        service_name: str = "",
        cert_file: Optional[str] = None,
        key_file: Optional[str] = None,
        ca_file: Optional[str] = None,
        heartbeat_interval: float = 0.25,
        logger: Optional[object] = None,
    ): ...

    async def connect(self, service_name: str, **kwargs) -> Connection: ...
    async def discover(self, service_name: str) -> ServiceInfo: ...
    async def list_services(self, filter: dict = {}) -> List[ServiceInfo]: ...
    async def register(self, info: ServiceInfo) -> None: ...
    async def deregister(self) -> None: ...
    async def close(self) -> None: ...
    def on(self, event: str, handler: Callable) -> None: ...

class Connection:
    async def send(self, data: bytes) -> None: ...
    async def receive(self) -> bytes: ...
    async def stream(self) -> AsyncIterator[bytes]: ...
    def health(self) -> HealthStatus: ...
    async def close(self) -> None: ...
```

### 4.3 Usage Example

```python
import asyncio
from narad_bridge import NaradClient

async def main():
    client = NaradClient(
        ncc_address="narad-cc.algoiq.com:8443",
        service_name="my-analytics-service",
        cert_file="/etc/narad/client.crt",
        key_file="/etc/narad/client.key",
    )

    # Connect to Ganesh analytics engine
    conn = await client.connect("ganesh-engine")
    await conn.send(b'{"query": "SELECT * FROM trades WHERE symbol=\"NIFTY\""}')
    result = await conn.receive()
    print(f"Result: {result}")

    await client.close()

asyncio.run(main())
```

---

## 5. Node.js / TypeScript SDK

### 5.1 Installation

```bash
npm install @algoiq/narad-bridge
```

### 5.2 API Reference

```typescript
import { NaradClient, Connection, ServiceInfo, HealthStatus } from '@algoiq/narad-bridge';

interface NaradConfig {
  nccAddress: string;
  serviceName?: string;
  tls?: {
    cert: Buffer | string;
    key: Buffer | string;
    ca?: Buffer | string;
  };
  heartbeatInterval?: number;
  logger?: Logger;
}

class NaradClient {
  constructor(config: NaradConfig);
  connect(serviceName: string, options?: ConnectOptions): Promise<Connection>;
  discover(serviceName: string): Promise<ServiceInfo>;
  listServices(filter?: ServiceFilter): Promise<ServiceInfo[]>;
  register(info: ServiceInfo): Promise<void>;
  deregister(): Promise<void>;
  close(): Promise<void>;
  on(event: string, handler: (...args: any[]) => void): void;
}

class Connection {
  send(data: Buffer | string): Promise<void>;
  receive(): Promise<Buffer>;
  stream(): AsyncIterable<Buffer>;
  health(): HealthStatus;
  close(): Promise<void>;
}
```

---

## 6. Java SDK

### 6.1 Dependency

```xml
<dependency>
  <groupId>com.algoiq</groupId>
  <artifactId>narad-bridge-java</artifactId>
  <version>1.0.0</version>
</dependency>
```

### 6.2 API Reference

```java
package com.algoiq.narad.bridge;

public class NaradClient implements AutoCloseable {
    public NaradClient(NaradConfig config);
    public Connection connect(String serviceName) throws NaradException;
    public Connection connect(String serviceName, ConnectOptions options) throws NaradException;
    public ServiceInfo discover(String serviceName) throws NaradException;
    public List<ServiceInfo> listServices(ServiceFilter filter) throws NaradException;
    public void register(ServiceInfo info) throws NaradException;
    public void deregister() throws NaradException;
    public void close();
    public void on(String event, EventHandler handler);
}

public class Connection implements AutoCloseable {
    public void send(byte[] data) throws NaradException;
    public byte[] receive() throws NaradException;
    public Stream<byte[]> stream();
    public HealthStatus health();
    public void close();
}
```

---

## 7. C++ SDK

```cpp
#include <narad/bridge.hpp>

namespace narad {

class Client {
public:
    explicit Client(const Config& config);
    ~Client();

    Connection connect(const std::string& service_name);
    Connection connect(const std::string& service_name, const ConnectOptions& options);
    ServiceInfo discover(const std::string& service_name);
    std::vector<ServiceInfo> list_services(const ServiceFilter& filter = {});
    void register_service(const ServiceInfo& info);
    void deregister();
    void close();

    void on(const std::string& event, EventCallback callback);
};

class Connection {
public:
    void send(const std::vector<uint8_t>& data);
    std::vector<uint8_t> receive(std::chrono::milliseconds timeout);
    HealthStatus health();
    void close();
};

} // namespace narad
```

---

## 8. Configuration

All SDKs share common configuration:

```yaml
narad:
  control_center: "narad-cc.algoiq.com:8443"
  service_name: "my-service"
  tls:
    cert: "/etc/narad/client.crt"
    key: "/etc/narad/client.key"
    ca: "/etc/narad/ca.crt"
  heartbeat_interval: 250ms
  reconnect:
    initial_delay: 1s
    max_delay: 30s
    multiplier: 2.0
    jitter: true
  load_balancer: "round_robin"
  timeout: 30s
  retry:
    max_attempts: 3
    backoff: "exponential"
```

---

*Document Status: Review*
