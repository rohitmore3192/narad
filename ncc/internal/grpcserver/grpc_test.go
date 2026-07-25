package grpcserver

import (
	"testing"
)

func TestAgentServer_Creation(t *testing.T) {
	t.Skip("requires database connection")

	server, err := NewAgentServer(nil, 0)
	if server != nil {
		defer server.GracefulStop()
	}
	_ = err
}

func TestHeartbeatTypes(t *testing.T) {
	hb := HeartbeatRequest{
		AgentID:     "test-agent",
		Status:      "healthy",
		CPUPercent:  45.5,
		RAMUsedBytes: 8589934592,
	}
	if hb.AgentID != "test-agent" {
		t.Error("agent ID mismatch")
	}
	if hb.Status != "healthy" {
		t.Error("status mismatch")
	}

	resp := HeartbeatResponse{
		Commands:   []string{"restart", "update"},
		ConfigDelta: []byte(`{"key":"value"}`),
	}
	if len(resp.Commands) != 2 {
		t.Error("expected 2 commands")
	}
}

func TestRegisterAgentTypes(t *testing.T) {
	req := RegisterAgentReq{
		AgentID:     "agent-01",
		Hostname:    "server01",
		OSType:      "linux",
		OSVersion:   "Ubuntu 22.04",
		AgentVersion: "1.0.0",
		CPUCores:    8,
		RAMTotalBytes: 34359738368,
	}
	if req.OSType != "linux" {
		t.Error("OS type mismatch")
	}

	resp := RegisterAgentResp{
		SessionToken: "sess-token-123",
		Status:       "registered",
		ServerID:     "srv-001",
	}
	if resp.Status != "registered" {
		t.Error("status mismatch")
	}
}

func TestTunnelTypes(t *testing.T) {
	req := TunnelReq{
		SourceAgentID: "agent-01",
		TargetAgentID: "agent-02",
		TargetService: "payment-api",
	}
	if req.TargetService != "payment-api" {
		t.Error("target service mismatch")
	}

	resp := TunnelResp{
		TunnelID:    "tun-001",
		PeerAddress: "10.0.1.20:443",
		SessionKey:  "key-123",
	}
	if resp.TunnelID != "tun-001" {
		t.Error("tunnel ID mismatch")
	}
}
