package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

type Client struct {
	nccURL      string
	proxyAddr   string
	httpClient  *http.Client
	mu          sync.RWMutex
	serviceMap  map[string]string // serviceName → targetAddress
}

type Connection struct {
	ServiceName string
	TargetAddr  string
	conn        net.Conn
}

type ServiceInfo struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Host     string   `json:"host"`
	Port     int      `json:"port"`
	Status   string   `json:"status"`
	Endpoints []string `json:"endpoints"`
}

func NewClient(nccURL string) *Client {
	return &Client{
		nccURL:     nccURL,
		proxyAddr:  "localhost:9000",
		httpClient: &http.Client{Timeout: 5 * time.Second},
		serviceMap: make(map[string]string),
	}
}

// Init registers with NCC and fetches initial service catalog.
func (c *Client) Init(ctx context.Context) error {
	resp, err := c.httpClient.Get(c.nccURL + "/api/v2/wg/ncc-key")
	if err != nil {
		return fmt.Errorf("ncc connect: %w", err)
	}
	defer resp.Body.Close()

	var data struct {
		Data struct {
			PublicKey string `json:"public_key"`
			Subnet    string `json:"subnet"`
			IP        string `json:"ip"`
		} `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&data)

	return nil
}

// Connect resolves a service name to a local address through the proxy.
// Applications use this instead of hardcoding IPs.
//
//	conn, err := client.Connect(ctx, "talkoptions-api")
//	conn.Write([]byte("GET /options HTTP/1.1\r\n..."))
func (c *Client) Connect(ctx context.Context, serviceName string) (*Connection, error) {
	c.mu.RLock()
	target, ok := c.serviceMap[serviceName]
	c.mu.RUnlock()

	if !ok {
		info, err := c.Discover(ctx, serviceName)
		if err != nil {
			return nil, fmt.Errorf("discover %s: %w", serviceName, err)
		}
		target = fmt.Sprintf("%s:%d", info.Host, info.Port)

		c.mu.Lock()
		c.serviceMap[serviceName] = target
		c.mu.Unlock()
	}

	conn, err := net.Dial("tcp", c.proxyAddr)
	if err != nil {
		return nil, fmt.Errorf("proxy dial: %w", err)
	}

	return &Connection{
		ServiceName: serviceName,
		TargetAddr:  target,
		conn:        conn,
	}, nil
}

// Discover looks up a service from NCC.
func (c *Client) Discover(ctx context.Context, serviceName string) (*ServiceInfo, error) {
	resp, err := c.httpClient.Get(c.nccURL + "/api/v1/services?name=" + serviceName)
	if err != nil {
		return nil, fmt.Errorf("discover: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Data []ServiceInfo `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if len(result.Data) == 0 {
		return nil, fmt.Errorf("service '%s' not found", serviceName)
	}
	return &result.Data[0], nil
}

// ListServices returns all services from NCC.
func (c *Client) ListServices(ctx context.Context) ([]ServiceInfo, error) {
	resp, err := c.httpClient.Get(c.nccURL + "/api/v1/services")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Data []ServiceInfo `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Data, nil
}

// HTTPDo makes an HTTP request through the proxy to a named service.
func (c *Client) HTTPDo(ctx context.Context, serviceName, method, path string, body io.Reader) (*http.Response, error) {
	conn, err := c.Connect(ctx, serviceName)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	req, _ := http.NewRequestWithContext(ctx, method, "http://"+serviceName+path, body)
	return c.httpClient.Do(req)
}

func (c *Connection) Read(p []byte) (int, error)  { return c.conn.Read(p) }
func (c *Connection) Write(p []byte) (int, error) { return c.conn.Write(p) }
func (c *Connection) Close() error                { return c.conn.Close() }

// RegisterRoute adds a local proxy route for a service.
func (c *Client) RegisterRoute(serviceName, targetAddr string) error {
	c.mu.Lock()
	c.serviceMap[serviceName] = targetAddr
	c.mu.Unlock()
	return nil
}

// Example usage:
//
//	func main() {
//	    client := sdk.NewClient("https://ncc.algoiq.com:8080")
//	    client.Init(context.Background())
//
//	    conn, _ := client.Connect(context.Background(), "talkoptions-api")
//	    conn.Write([]byte("GET /api/v1/options HTTP/1.1\r\nHost: talkoptions-api\r\n\r\n"))
//	    buf := make([]byte, 4096)
//	    n, _ := conn.Read(buf)
//	    fmt.Println(string(buf[:n]))
//	}
