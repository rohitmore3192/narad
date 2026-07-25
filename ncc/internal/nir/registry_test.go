package nir

import (
	"testing"
)

func TestValidTransitions_HasExpectedEntries(t *testing.T) {
	expected := []string{
		"pending", "provisioning", "queued", "building", "deploying",
		"starting", "healthy", "warning", "degraded", "recovering",
		"failed", "maintenance", "archived",
	}

	for _, state := range expected {
		if _, ok := validTransitions[state]; !ok {
			t.Errorf("expected state %q in validTransitions map", state)
		}
	}

	if len(validTransitions) != len(expected) {
		t.Errorf("validTransitions has %d states, expected %d", len(validTransitions), len(expected))
	}
}

func TestValidTransitions_SpecificTransitions(t *testing.T) {
	tests := []struct {
		from      string
		to        string
		isAllowed bool
	}{
		{"pending", "provisioning", true},
		{"pending", "queued", true},
		{"pending", "archived", true},
		{"provisioning", "deploying", true},
		{"provisioning", "failed", true},
		{"healthy", "warning", true},
		{"healthy", "maintenance", true},
		{"healthy", "archived", true},
		{"degraded", "recovering", true},
		{"degraded", "healthy", true},
		{"failed", "recovering", true},
		{"maintenance", "healthy", true},
		// Invalid transitions
		{"archived", "healthy", false},
		{"failed", "healthy", false},
		{"healthy", "failed", false},
		{"pending", "healthy", false},
		{"starting", "pending", false},
	}

	for _, tt := range tests {
		t.Run(tt.from+"->"+tt.to, func(t *testing.T) {
			allowed, ok := validTransitions[tt.from]
			if !ok {
				t.Fatalf("state %q not in validTransitions", tt.from)
			}
			isAllowed := allowed[tt.to]
			if isAllowed != tt.isAllowed {
				t.Errorf("transition %s -> %s: got allowed=%v, want %v", tt.from, tt.to, isAllowed, tt.isAllowed)
			}
		})
	}
}

func TestStrPtr(t *testing.T) {
	tests := []struct {
		input string
	}{
		{"hello"},
		{"world"},
		{""},
	}

	for _, tt := range tests {
		p := strPtr(tt.input)
		if p == nil {
			t.Fatal("strPtr returned nil")
		}
		if *p != tt.input {
			t.Errorf("strPtr(%q) = %q, want %q", tt.input, *p, tt.input)
		}
	}
}

func TestQueryFilter_Defaults(t *testing.T) {
	f := QueryFilter{}
	if f.Limit != 0 {
		t.Errorf("default Limit should be 0, got %d", f.Limit)
	}
	if f.Offset != 0 {
		t.Errorf("default Offset should be 0, got %d", f.Offset)
	}
	if f.Type != "" {
		t.Errorf("default Type should be empty, got %s", f.Type)
	}
	if f.State != "" {
		t.Errorf("default State should be empty, got %s", f.State)
	}
}

func TestInvalidStateTransition_Rejected(t *testing.T) {
	// Test that the validTransitions map rejects invalid transitions
	invalidTransitions := []struct {
		from string
		to   string
	}{
		{"archived", "healthy"},
		{"archived", "pending"},
		{"healthy", "failed"},
		{"failed", "healthy"},
		{"pending", "healthy"},
		{"starting", "pending"},
		{"starting", "archived"},
	}

	for _, tt := range invalidTransitions {
		t.Run(tt.from+"->"+tt.to, func(t *testing.T) {
			allowed, ok := validTransitions[tt.from]
			if !ok {
				t.Errorf("state %q missing from validTransitions", tt.from)
				return
			}
			if allowed[tt.to] {
				t.Errorf("transition %s -> %s should be rejected but is allowed", tt.from, tt.to)
			}
		})
	}
}
