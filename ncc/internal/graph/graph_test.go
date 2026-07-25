package graph

import (
	"encoding/json"
	"testing"
)

func TestNode_MarshalUnmarshal(t *testing.T) {
	original := Node{
		ID:     "node-001",
		Type:   "application",
		Name:   "my-service",
		State:  "healthy",
		Health: "green",
		Metadata: map[string]interface{}{
			"version": "2.1.0",
			"region":  "us-east-1",
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal Node: %v", err)
	}

	var decoded Node
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal Node: %v", err)
	}

	if decoded.ID != original.ID {
		t.Errorf("ID = %q, want %q", decoded.ID, original.ID)
	}
	if decoded.Type != original.Type {
		t.Errorf("Type = %q, want %q", decoded.Type, original.Type)
	}
	if decoded.Name != original.Name {
		t.Errorf("Name = %q, want %q", decoded.Name, original.Name)
	}
	if decoded.State != original.State {
		t.Errorf("State = %q, want %q", decoded.State, original.State)
	}
	if decoded.Health != original.Health {
		t.Errorf("Health = %q, want %q", decoded.Health, original.Health)
	}
	if decoded.Metadata["version"] != "2.1.0" {
		t.Error("Metadata version mismatch")
	}
}

func TestEdge_MarshalUnmarshal(t *testing.T) {
	original := Edge{
		Source:   "node-a",
		Target:   "node-b",
		Type:     "depends_on",
		Label:    "database connection",
		Critical: true,
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal Edge: %v", err)
	}

	var decoded Edge
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal Edge: %v", err)
	}

	if decoded.Source != original.Source {
		t.Errorf("Source = %q, want %q", decoded.Source, original.Source)
	}
	if decoded.Target != original.Target {
		t.Errorf("Target = %q, want %q", decoded.Target, original.Target)
	}
	if decoded.Type != original.Type {
		t.Errorf("Type = %q, want %q", decoded.Type, original.Type)
	}
	if decoded.Label != original.Label {
		t.Errorf("Label = %q, want %q", decoded.Label, original.Label)
	}
	if decoded.Critical != original.Critical {
		t.Errorf("Critical = %v, want %v", decoded.Critical, original.Critical)
	}
}

func TestGraph_MarshalUnmarshal(t *testing.T) {
	original := Graph{
		Nodes: []Node{
			{ID: "1", Type: "server", Name: "srv-01", State: "online"},
			{ID: "2", Type: "app", Name: "web-app", State: "healthy"},
		},
		Edges: []Edge{
			{Source: "2", Target: "1", Type: "runs_on", Label: "runs on", Critical: true},
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal Graph: %v", err)
	}

	var decoded Graph
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal Graph: %v", err)
	}

	if len(decoded.Nodes) != len(original.Nodes) {
		t.Errorf("Nodes count = %d, want %d", len(decoded.Nodes), len(original.Nodes))
	}
	if len(decoded.Edges) != len(original.Edges) {
		t.Errorf("Edges count = %d, want %d", len(decoded.Edges), len(original.Edges))
	}
}

func TestNew_KnowledgeGraph(t *testing.T) {
	t.Skip("requires database")
}
