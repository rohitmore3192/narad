package automation

import (
	"encoding/json"
	"testing"
)

func TestRuleStatusConstants(t *testing.T) {
	tests := []struct {
		constant RuleStatus
		value    string
	}{
		{RuleEnabled, "enabled"},
		{RuleDisabled, "disabled"},
		{RuleRunning, "running"},
		{RuleError, "error"},
	}

	for _, tt := range tests {
		if string(tt.constant) != tt.value {
			t.Errorf("%v = %q, want %q", tt.constant, string(tt.constant), tt.value)
		}
	}

	// Verify distinct
	seen := map[string]bool{}
	for _, tt := range tests {
		if seen[string(tt.constant)] {
			t.Errorf("duplicate RuleStatus: %s", tt.constant)
		}
		seen[string(tt.constant)] = true
	}
}

func TestTriggerTypeConstants(t *testing.T) {
	tests := []struct {
		constant TriggerType
		value    string
	}{
		{TriggerCPUThreshold, "cpu_threshold"},
		{TriggerMemoryThreshold, "memory_threshold"},
		{TriggerDiskThreshold, "disk_threshold"},
		{TriggerTunnelDown, "tunnel_down"},
		{TriggerTunnelDegraded, "tunnel_degraded"},
		{TriggerSSLCertExpiring, "ssl_expiring"},
		{TriggerSSLCertExpired, "ssl_expired"},
		{TriggerServiceDown, "service_down"},
		{TriggerPM2Crashed, "pm2_crashed"},
		{TriggerAlertFired, "alert_fired"},
		{TriggerHealthChanged, "health_changed"},
		{TriggerDeploymentDone, "deployment_complete"},
	}

	for _, tt := range tests {
		if string(tt.constant) != tt.value {
			t.Errorf("%v = %q, want %q", tt.constant, string(tt.constant), tt.value)
		}
	}

	// Verify all are distinct
	seen := map[string]bool{}
	for _, tt := range tests {
		if seen[string(tt.constant)] {
			t.Errorf("duplicate TriggerType: %s", tt.constant)
		}
		seen[string(tt.constant)] = true
	}
}

func TestActionTypeConstants(t *testing.T) {
	tests := []struct {
		constant ActionType
		value    string
	}{
		{ActionRestart, "restart"},
		{ActionStop, "stop"},
		{ActionStart, "start"},
		{ActionScale, "scale"},
		{ActionFailover, "failover"},
		{ActionNotify, "notify"},
		{ActionReconnect, "reconnect"},
		{ActionRenewCert, "renew_cert"},
		{ActionBackup, "backup"},
		{ActionRollback, "rollback"},
		{ActionRunScript, "run_script"},
		{ActionMoveApp, "move_app"},
		{ActionRotateLogs, "rotate_logs"},
	}

	for _, tt := range tests {
		if string(tt.constant) != tt.value {
			t.Errorf("%v = %q, want %q", tt.constant, string(tt.constant), tt.value)
		}
	}

	seen := map[string]bool{}
	for _, tt := range tests {
		if seen[string(tt.constant)] {
			t.Errorf("duplicate ActionType: %s", tt.constant)
		}
		seen[string(tt.constant)] = true
	}
}

func TestMustMarshal_Roundtrip(t *testing.T) {
	tests := []struct {
		name  string
		input interface{}
	}{
		{
			name: "map",
			input: map[string]interface{}{
				"threshold": 90.0,
				"enabled":   true,
				"name":      "test",
			},
		},
		{
			name: "slice",
			input: []int{1, 2, 3, 4, 5},
		},
		{
			name: "struct",
			input: ActionStep{
				Type:     ActionRestart,
				Target:   "my-app",
				Severity: "critical",
			},
		},
		{
			name:  "string",
			input: "hello world",
		},
		{
			name:  "number",
			input: 42,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := mustMarshal(tt.input)
			if len(raw) == 0 {
				t.Error("mustMarshal returned empty bytes")
			}

			// Re-parse to verify valid JSON
			var decoded interface{}
			if err := json.Unmarshal(raw, &decoded); err != nil {
				t.Errorf("failed to unmarshal mustMarshal output: %v", err)
			}
		})
	}
}

func TestMustMarshal_ActionStepRoundtrip(t *testing.T) {
	original := []ActionStep{
		{Type: ActionRestart, Target: "my-app"},
		{Type: ActionNotify, Message: "Hello", Severity: "info"},
	}

	raw := mustMarshal(original)

	var decoded []ActionStep
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(decoded) != len(original) {
		t.Fatalf("got %d steps, want %d", len(decoded), len(original))
	}
	if decoded[0].Type != original[0].Type {
		t.Errorf("first action Type = %q, want %q", decoded[0].Type, original[0].Type)
	}
	if decoded[1].Severity != original[1].Severity {
		t.Errorf("second action Severity = %q, want %q", decoded[1].Severity, original[1].Severity)
	}
}
