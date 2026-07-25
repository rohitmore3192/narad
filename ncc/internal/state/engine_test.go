package state

import (
	"encoding/json"
	"testing"
)

func TestDriftActionConstants(t *testing.T) {
	tests := []struct {
		constant DriftAction
		value    string
	}{
		{ActionRestart, "restart"},
		{ActionRecreate, "recreate"},
		{ActionFailover, "failover"},
		{ActionNotify, "notify_only"},
	}

	for _, tt := range tests {
		if string(tt.constant) != tt.value {
			t.Errorf("%v = %q, want %q", tt.constant, string(tt.constant), tt.value)
		}
	}

	// Verify all are distinct
	seen := map[string]bool{}
	all := []DriftAction{ActionRestart, ActionRecreate, ActionFailover, ActionNotify}
	for _, a := range all {
		if seen[string(a)] {
			t.Errorf("duplicate DriftAction: %s", a)
		}
		seen[string(a)] = true
	}
}

func TestRepairPolicy_Defaults(t *testing.T) {
	p := RepairPolicy{}
	if p.Enabled {
		t.Error("default Enabled should be false")
	}
	if p.MaxRepairsPerHour != 0 {
		t.Errorf("default MaxRepairsPerHour = %d, want 0", p.MaxRepairsPerHour)
	}
	if p.CooldownSeconds != 0 {
		t.Errorf("default CooldownSeconds = %d, want 0", p.CooldownSeconds)
	}
	if p.Strategy != "" {
		t.Errorf("default Strategy = %q, want empty", p.Strategy)
	}
}

func TestRepairPolicy_MarshalUnmarshal(t *testing.T) {
	original := RepairPolicy{
		Enabled:             true,
		MaxRepairsPerHour:   3,
		CooldownSeconds:     300,
		EscalationAfterFail: 3,
		Strategy:            ActionRestart,
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded RepairPolicy
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.Enabled != original.Enabled {
		t.Errorf("Enabled = %v, want %v", decoded.Enabled, original.Enabled)
	}
	if decoded.MaxRepairsPerHour != original.MaxRepairsPerHour {
		t.Errorf("MaxRepairsPerHour = %d, want %d", decoded.MaxRepairsPerHour, original.MaxRepairsPerHour)
	}
	if decoded.Strategy != original.Strategy {
		t.Errorf("Strategy = %q, want %q", decoded.Strategy, original.Strategy)
	}
}

func TestNew_Engine(t *testing.T) {
	t.Skip("requires database")
}
