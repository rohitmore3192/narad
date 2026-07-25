package graph

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type Node struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Name        string                 `json:"name"`
	State       string                 `json:"state"`
	Health      string                 `json:"health"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type Edge struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	Type     string `json:"type"`
	Label    string `json:"label"`
	Critical bool   `json:"critical"`
}

type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

type DependencyChain struct {
	Path  []Node `json:"path"`
	Edges []Edge `json:"edges"`
	Depth int    `json:"depth"`
}

type ImpactReport struct {
	Entity          Node     `json:"entity"`
	DirectImpact    []Node   `json:"direct_impact"`
	IndirectImpact  []Node   `json:"indirect_impact"`
	TotalAffected   int      `json:"total_affected"`
	CriticalPath    bool     `json:"critical_path"`
	Recommendations []string `json:"recommendations"`
}

type KnowledgeGraph struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *KnowledgeGraph {
	return &KnowledgeGraph{db: db}
}

func (kg *KnowledgeGraph) Build() (*Graph, error) {
	graph := &Graph{Nodes: []Node{}, Edges: []Edge{}}

	// Load all NIR entities
	rows, err := kg.db.Queryx(`SELECT id, entity_type, entity_name, state, health, metadata FROM registry_entities WHERE deleted_at IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("query entities: %w", err)
	}
	defer rows.Close()

	nodeMap := map[string]bool{}
	for rows.Next() {
		var n Node
		var meta json.RawMessage
		if err := rows.Scan(&n.ID, &n.Type, &n.Name, &n.State, &n.Health, &meta); err != nil {
			continue
		}
		json.Unmarshal(meta, &n.Metadata)
		graph.Nodes = append(graph.Nodes, n)
		nodeMap[n.ID] = true
	}

	// Also load servers
	serverRows, _ := kg.db.Queryx(`SELECT server_id::text as id, 'server' as entity_type, name as entity_name, status as state, status as health, '{}'::jsonb as metadata FROM servers`)
	if serverRows != nil {
		defer serverRows.Close()
		for serverRows.Next() {
			var n Node
			var meta json.RawMessage
			serverRows.Scan(&n.ID, &n.Type, &n.Name, &n.State, &n.Health, &meta)
			if !nodeMap[n.ID] {
				graph.Nodes = append(graph.Nodes, n)
				nodeMap[n.ID] = true
			}
		}
	}

	// Load PM2 processes
	pm2Rows, _ := kg.db.Queryx(`SELECT id::text, 'pm2_process' as entity_type, name as entity_name, status as state, status as health, '{}'::jsonb as metadata FROM pm2_processes`)
	if pm2Rows != nil {
		defer pm2Rows.Close()
		for pm2Rows.Next() {
			var n Node
			var meta json.RawMessage
			pm2Rows.Scan(&n.ID, &n.Type, &n.Name, &n.State, &n.Health, &meta)
			if !nodeMap[n.ID] {
				graph.Nodes = append(graph.Nodes, n)
				nodeMap[n.ID] = true
			}
		}
	}

	// Load dependencies
	depRows, err := kg.db.Queryx(`SELECT source_id, target_id, dependency_type, is_critical FROM registry_dependencies`)
	if err == nil {
		defer depRows.Close()
		for depRows.Next() {
			var e Edge
			depRows.Scan(&e.Source, &e.Target, &e.Type, &e.Critical)
			e.Label = e.Type
			graph.Edges = append(graph.Edges, e)
		}
	}

	// Add implicit edges: PM2 → Server, Tunnel → Agent
	type pm2Link struct {
		ID       string `db:"id"`
		ServerID string `db:"server_id"`
	}
	var pm2Links []pm2Link
	kg.db.Select(&pm2Links, `SELECT id::text, server_id::text FROM pm2_processes`)
	for _, p := range pm2Links {
		graph.Edges = append(graph.Edges, Edge{Source: p.ID, Target: p.ServerID, Type: "runs_on", Label: "runs on", Critical: true})
	}

	type tunnelLink struct {
		ID        string `db:"id"`
		SourceID  string `db:"source_agent_id"`
		TargetID  string `db:"dest_agent_id"`
	}
	var tunnels []tunnelLink
	kg.db.Select(&tunnels, `SELECT id::text, source_agent_id::text, dest_agent_id::text FROM tunnels WHERE status='established'`)
	for _, t := range tunnels {
		graph.Edges = append(graph.Edges, Edge{Source: t.ID, Target: t.SourceID, Type: "source_agent", Label: "source", Critical: true})
		graph.Edges = append(graph.Edges, Edge{Source: t.ID, Target: t.TargetID, Type: "target_agent", Label: "target", Critical: true})
	}

	log.Info().Int("nodes", len(graph.Nodes)).Int("edges", len(graph.Edges)).Msg("knowledge graph built")
	return graph, nil
}

func (kg *KnowledgeGraph) GetEntity(entityID string) (*Node, error) {
	var n Node
	var meta json.RawMessage
	err := kg.db.QueryRowx(`SELECT id, entity_type, entity_name, state, health, metadata FROM registry_entities WHERE id=$1`, entityID).
		Scan(&n.ID, &n.Type, &n.Name, &n.State, &n.Health, &meta)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(meta, &n.Metadata)
	return &n, nil
}

func (kg *KnowledgeGraph) GetDependencies(entityID string, direction string) (*Graph, error) {
	graph := &Graph{}
	nodeMap := map[string]bool{}

	var deps []Edge
	if direction == "downstream" || direction == "both" {
		kg.db.Select(&deps, `SELECT source_id, target_id, dependency_type, is_critical FROM registry_dependencies WHERE source_id=$1`, entityID)
		for _, d := range deps {
			graph.Edges = append(graph.Edges, d)
			nodeMap[d.Source] = true
			nodeMap[d.Target] = true
		}
	}
	if direction == "upstream" || direction == "both" {
		var upDeps []Edge
		kg.db.Select(&upDeps, `SELECT source_id, target_id, dependency_type, is_critical FROM registry_dependencies WHERE target_id=$1`, entityID)
		for _, d := range upDeps {
			graph.Edges = append(graph.Edges, d)
			nodeMap[d.Source] = true
			nodeMap[d.Target] = true
		}
	}

	for id := range nodeMap {
		n, err := kg.GetEntity(id)
		if err == nil {
			graph.Nodes = append(graph.Nodes, *n)
		}
	}

	return graph, nil
}

func (kg *KnowledgeGraph) ImpactAnalysis(entityID string) (*ImpactReport, error) {
	entity, err := kg.GetEntity(entityID)
	if err != nil {
		return nil, fmt.Errorf("entity not found: %w", err)
	}

	report := &ImpactReport{Entity: *entity}

	// Direct dependents (who depends on this entity?)
	var directDeps []struct {
		SourceID string `db:"source_id"`
		Type     string `db:"dependency_type"`
		Critical bool   `db:"is_critical"`
	}
	kg.db.Select(&directDeps, `SELECT source_id, dependency_type, is_critical FROM registry_dependencies WHERE target_id=$1`, entityID)

	for _, d := range directDeps {
		n, err := kg.GetEntity(d.SourceID)
		if err == nil {
			report.DirectImpact = append(report.DirectImpact, *n)
			if d.Critical {
				report.CriticalPath = true
			}
		}
	}

	// Indirect dependents (dependents of direct dependents)
	visited := map[string]bool{entityID: true}
	for _, d := range directDeps {
		if visited[d.SourceID] {
			continue
		}
		visited[d.SourceID] = true
		var indirect []struct {
			SourceID string `db:"source_id"`
		}
		kg.db.Select(&indirect, `SELECT source_id FROM registry_dependencies WHERE target_id=$1`, d.SourceID)
		for _, ind := range indirect {
			if !visited[ind.SourceID] {
				n, err := kg.GetEntity(ind.SourceID)
				if err == nil {
					report.IndirectImpact = append(report.IndirectImpact, *n)
					visited[ind.SourceID] = true
				}
			}
		}
	}

	report.TotalAffected = len(report.DirectImpact) + len(report.IndirectImpact)

	// Recommendations
	if report.CriticalPath {
		report.Recommendations = append(report.Recommendations, "CRITICAL: Entity has critical dependents — schedule maintenance window")
	}
	if report.TotalAffected > 5 {
		report.Recommendations = append(report.Recommendations, fmt.Sprintf("HIGH IMPACT: %d entities will be affected — coordinate with all teams", report.TotalAffected))
	}
	if len(report.DirectImpact) > 0 {
		report.Recommendations = append(report.Recommendations, fmt.Sprintf("Directly affects: %s", joinNames(report.DirectImpact)))
	}

	return report, nil
}

func (kg *KnowledgeGraph) FindPath(sourceID, targetID string) (*DependencyChain, error) {
	type bfsNode struct {
		id    string
		path  []Node
		edges []Edge
	}

	visited := map[string]bool{sourceID: true}
	queue := []bfsNode{{id: sourceID}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current.id == targetID {
			return &DependencyChain{
				Path:  current.path,
				Edges: current.edges,
				Depth: len(current.path),
			}, nil
		}

		var neighbors []Edge
		kg.db.Select(&neighbors, `SELECT source_id, target_id, dependency_type, is_critical FROM registry_dependencies WHERE source_id=$1`, current.id)

		for _, edge := range neighbors {
			if !visited[edge.Target] {
				visited[edge.Target] = true
				n, err := kg.GetEntity(edge.Target)
				if err != nil {
					continue
				}
				newPath := make([]Node, len(current.path))
				copy(newPath, current.path)
				newPath = append(newPath, *n)

				newEdges := make([]Edge, len(current.edges))
				copy(newEdges, current.edges)
				newEdges = append(newEdges, edge)

				queue = append(queue, bfsNode{id: edge.Target, path: newPath, edges: newEdges})
			}
		}
	}

	return nil, fmt.Errorf("no path found from %s to %s", sourceID, targetID)
}

func (kg *KnowledgeGraph) QueryEntities(types []string, search string) ([]Node, error) {
	var nodes []Node
	query := `SELECT id, entity_type, entity_name, state, health, metadata FROM registry_entities WHERE deleted_at IS NULL`
	args := []interface{}{}
	argIdx := 1

	if len(types) > 0 {
		placeholders := []string{}
		for _, t := range types {
			placeholders = append(placeholders, fmt.Sprintf("$%d", argIdx))
			args = append(args, t)
			argIdx++
		}
		query += ` AND entity_type IN (` + strings.Join(placeholders, ",") + `)`
	}

	if search != "" {
		query += fmt.Sprintf(` AND (entity_name ILIKE '%%' || $%d || '%%' OR entity_type ILIKE '%%' || $%d || '%%')`, argIdx, argIdx)
		args = append(args, search)
		argIdx++
	}

	query += ` ORDER BY entity_type, entity_name LIMIT 100`

	rows, err := kg.db.Queryx(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var n Node
		var meta json.RawMessage
		rows.Scan(&n.ID, &n.Type, &n.Name, &n.State, &n.Health, &meta)
		json.Unmarshal(meta, &n.Metadata)
		nodes = append(nodes, n)
	}
	return nodes, nil
}

func (kg *KnowledgeGraph) Stats() (map[string]interface{}, error) {
	var totalEntities int
	kg.db.Get(&totalEntities, `SELECT COUNT(*) FROM registry_entities WHERE deleted_at IS NULL`)
	var totalDeps int
	kg.db.Get(&totalDeps, `SELECT COUNT(*) FROM registry_dependencies`)

	type typeCount struct {
		Type  string `db:"entity_type"`
		Count int    `db:"count"`
	}
	var typeCounts []typeCount
	kg.db.Select(&typeCounts, `SELECT entity_type, COUNT(*) as count FROM registry_entities WHERE deleted_at IS NULL GROUP BY entity_type ORDER BY count DESC`)

	byType := map[string]int{}
	for _, tc := range typeCounts {
		byType[tc.Type] = tc.Count
	}

	return map[string]interface{}{
		"total_entities":    totalEntities,
		"total_dependencies": totalDeps,
		"entities_by_type":  byType,
		"graph_density":     float64(totalDeps) / float64(totalEntities) / float64(totalEntities-1),
	}, nil
}

func joinNames(nodes []Node) string {
	names := make([]string, len(nodes))
	for i, n := range nodes {
		names[i] = n.Name
	}
	return strings.Join(names, ", ")
}
