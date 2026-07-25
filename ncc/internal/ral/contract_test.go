package ral

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCapabilityConstants(t *testing.T) {
	expected := map[Capability]bool{
		CapDeploy: true, CapStart: true, CapStop: true, CapRestart: true,
		CapLogs: true, CapMetrics: true, CapHealth: true, CapBackup: true,
		CapRestore: true, CapConfig: true, CapEnvVars: true, CapScale: true,
		CapSSL: true, CapRollback: true, CapAutoRepair: true, CapMonitor: true,
		CapVersion: true,
	}

	if len(expected) != 17 {
		t.Errorf("expected 17 Capability constants, got %d", len(expected))
	}

	// Verify all are distinct
	seen := map[string]bool{}
	for c := range expected {
		if seen[string(c)] {
			t.Errorf("duplicate Capability: %s", c)
		}
		seen[string(c)] = true
	}
}

func TestEntityTypeConstants(t *testing.T) {
	expected := []EntityType{
		TypeApplication, TypeDatabase, TypeProxy, TypeTunnel, TypeService,
	}

	if len(expected) != 5 {
		t.Errorf("expected 5 EntityType constants, got %d", len(expected))
	}

	seen := map[string]bool{}
	for _, e := range expected {
		if seen[string(e)] {
			t.Errorf("duplicate EntityType: %s", e)
		}
		seen[string(e)] = true
	}
}

func TestPluginCategoryConstants(t *testing.T) {
	expected := []PluginCategory{
		CategoryRuntime, CategoryDatabase, CategoryProxy, CategoryTunnel,
		CategoryMonitor, CategoryStorage, CategoryMessaging,
	}

	if len(expected) != 7 {
		t.Errorf("expected 7 PluginCategory constants, got %d", len(expected))
	}

	seen := map[string]bool{}
	for _, c := range expected {
		if seen[string(c)] {
			t.Errorf("duplicate PluginCategory: %s", c)
		}
		seen[string(c)] = true
	}
}

func TestEntityStatus_MarshalUnmarshal(t *testing.T) {
	original := EntityStatus{
		State:     "healthy",
		Healthy:   true,
		Uptime:    5 * time.Hour,
		PID:       12345,
		StartedAt: time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC),
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal EntityStatus: %v", err)
	}

	var decoded EntityStatus
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal EntityStatus: %v", err)
	}

	if decoded.State != original.State {
		t.Errorf("State = %q, want %q", decoded.State, original.State)
	}
	if decoded.Healthy != original.Healthy {
		t.Errorf("Healthy = %v, want %v", decoded.Healthy, original.Healthy)
	}
	if decoded.PID != original.PID {
		t.Errorf("PID = %d, want %d", decoded.PID, original.PID)
	}
}

func TestMetricsSnapshot_MarshalUnmarshal(t *testing.T) {
	original := MetricsSnapshot{
		CPUPercent:   42.5,
		MemoryMB:     1024.0,
		DiskMB:       50000.0,
		NetworkRxBps: 1000.0,
		NetworkTxBps: 500.0,
		RequestRate:  250.0,
		ErrorRate:    2.5,
		LatencyP95Ms: 150.0,
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal MetricsSnapshot: %v", err)
	}

	var decoded MetricsSnapshot
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal MetricsSnapshot: %v", err)
	}

	if decoded.CPUPercent != original.CPUPercent {
		t.Errorf("CPUPercent = %f, want %f", decoded.CPUPercent, original.CPUPercent)
	}
	if decoded.MemoryMB != original.MemoryMB {
		t.Errorf("MemoryMB = %f, want %f", decoded.MemoryMB, original.MemoryMB)
	}
	if decoded.ErrorRate != original.ErrorRate {
		t.Errorf("ErrorRate = %f, want %f", decoded.ErrorRate, original.ErrorRate)
	}
}

func TestDeployRequest_MarshalUnmarshal(t *testing.T) {
	original := DeployRequest{
		Version:     "v2.1.0",
		ArtifactURL: "https://artifacts.example.com/app-v2.1.0.tar.gz",
		Strategy:    "rolling",
		Metadata: map[string]string{
			"commit": "abc123",
			"branch": "main",
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal DeployRequest: %v", err)
	}

	var decoded DeployRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal DeployRequest: %v", err)
	}

	if decoded.Version != original.Version {
		t.Errorf("Version = %q, want %q", decoded.Version, original.Version)
	}
	if decoded.ArtifactURL != original.ArtifactURL {
		t.Errorf("ArtifactURL = %q, want %q", decoded.ArtifactURL, original.ArtifactURL)
	}
	if decoded.Strategy != original.Strategy {
		t.Errorf("Strategy = %q, want %q", decoded.Strategy, original.Strategy)
	}
	if decoded.Metadata["commit"] != original.Metadata["commit"] {
		t.Errorf("Metadata commit mismatch")
	}
}
