package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type NCCClient struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewNCCClient(baseURL, token string) *NCCClient {
	if baseURL == "" {
		baseURL = "http://localhost:9099"
	}
	return &NCCClient{
		baseURL: baseURL,
		token:   token,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *NCCClient) Get(path string) (map[string]interface{}, error) {
	return c.do("GET", path, nil)
}

func (c *NCCClient) Post(path string, body interface{}) (map[string]interface{}, error) {
	return c.do("POST", path, body)
}

func (c *NCCClient) Put(path string, body interface{}) (map[string]interface{}, error) {
	return c.do("PUT", path, body)
}

func (c *NCCClient) Delete(path string) (map[string]interface{}, error) {
	return c.do("DELETE", path, nil)
}

func (c *NCCClient) do(method, path string, body interface{}) (map[string]interface{}, error) {
	var bodyReader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connect: %w — is NCC running at %s?", err, c.baseURL)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode (%d): %w", resp.StatusCode, err)
	}

	if resp.StatusCode >= 400 {
		errMsg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		if e, ok := result["error"]; ok {
			errMsg = fmt.Sprintf("%v", e)
		}
		return nil, fmt.Errorf(errMsg)
	}

	return result, nil
}

func formatJSON(v interface{}) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}
