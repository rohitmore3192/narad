package aiops

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type RAGPipeline struct {
	db *sqlx.DB
}

type RAGContext struct {
	Entities       []EntitySnapshot
	RecentMetrics  []MetricSnapshot
	RecentLogs     []LogSnapshot
	RecentAlerts   []string
	RecentDeploys  []string
	RelatedDocs    []DocChunk
	TunnelStatus   []TunnelSnapshot
	ConfigDrifts   []string
}

type EntitySnapshot struct {
	EntityName string `json:"entity_name" db:"entity_name"`
	EntityType string `json:"entity_type" db:"entity_type"`
	State      string `json:"state" db:"state"`
	Health     string `json:"health" db:"health"`
}

type MetricSnapshot struct {
	MetricName string  `json:"metric_name"`
	Value      float64 `json:"value"`
	Unit       string  `json:"unit"`
}

type LogSnapshot struct {
	Level   string `json:"level"`
	Source  string `json:"source"`
	Message string `json:"message"`
}

type TunnelSnapshot struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Type   string `json:"type"`
}

type DocChunk struct {
	Title   string `db:"title"`
	Content string `db:"content"`
}

func NewRAGPipeline(db *sqlx.DB) *RAGPipeline {
	return &RAGPipeline{db: db}
}

func (rag *RAGPipeline) AssembleContext(ctx context.Context, query AIQuery) (*RAGContext, error) {
	ragCtx := &RAGContext{}

	// 1. NIR entities matching query
	entities, err := rag.queryEntities(query)
	if err == nil {
		ragCtx.Entities = entities
	}

	// 2. Recent metrics for referenced entities
	if len(query.EntityIDs) > 0 {
		metrics, _ := rag.queryMetrics(query.EntityIDs[0])
		ragCtx.RecentMetrics = metrics
	}

	// 3. Recent logs (ERROR/WARN)
	logs, _ := rag.queryLogs()
	ragCtx.RecentLogs = logs

	// 4. Active alerts
	alerts, _ := rag.queryAlerts()
	ragCtx.RecentAlerts = alerts

	// 5. Tunnel status
	tunnels, _ := rag.queryTunnels()
	ragCtx.TunnelStatus = tunnels

	// 6. Related documentation
	docs, _ := rag.searchDocs(query.Query)
	ragCtx.RelatedDocs = docs

	log.Debug().Int("entities", len(ragCtx.Entities)).Int("alerts", len(ragCtx.RecentAlerts)).Int("docs", len(ragCtx.RelatedDocs)).Msg("RAG context assembled")

	return ragCtx, nil
}

func (rag *RAGPipeline) queryEntities(query AIQuery) ([]EntitySnapshot, error) {
	var entities []EntitySnapshot

	search := query.Query
	if len(query.EntityIDs) > 0 {
		search = query.EntityIDs[0]
	}

	err := rag.db.Select(&entities, `
		SELECT entity_name, entity_type, state, health FROM registry_entities
		WHERE deleted_at IS NULL AND (entity_name ILIKE '%' || $1 || '%' OR entity_type ILIKE '%' || $1 || '%')
		LIMIT 10
	`, search)
	if err != nil {
		return nil, err
	}
	if len(entities) == 0 {
		err = rag.db.Select(&entities, `SELECT entity_name, entity_type, state, health FROM registry_entities WHERE deleted_at IS NULL LIMIT 5`)
	}
	return entities, err
}

func (rag *RAGPipeline) queryMetrics(entityID string) ([]MetricSnapshot, error) {
	var metrics []MetricSnapshot
	err := rag.db.Select(&metrics, `
		SELECT 'cpu' as metric_name, COALESCE(cpu_percent, 0) as value, '%' as unit FROM system_metrics WHERE server_id = $1 ORDER BY recorded_at DESC LIMIT 1
	`, entityID)
	return metrics, err
}

func (rag *RAGPipeline) queryLogs() ([]LogSnapshot, error) {
	var logs []LogSnapshot
	err := rag.db.Select(&logs, `
		SELECT level, source, message FROM logs WHERE level IN ('ERROR','WARN') ORDER BY created_at DESC LIMIT 20
	`)
	return logs, err
}

func (rag *RAGPipeline) queryAlerts() ([]string, error) {
	var alerts []string
	err := rag.db.Select(&alerts, `
		SELECT message FROM alerts WHERE status = 'active' ORDER BY created_at DESC LIMIT 10
	`)
	return alerts, err
}

func (rag *RAGPipeline) queryTunnels() ([]TunnelSnapshot, error) {
	var tunnels []TunnelSnapshot
	err := rag.db.Select(&tunnels, `
		SELECT id, status, 'tunnel' as type FROM tunnels WHERE status IN ('failed','degraded') LIMIT 10
	`)
	return tunnels, err
}

func (rag *RAGPipeline) searchDocs(query string) ([]DocChunk, error) {
	var docs []DocChunk
	err := rag.db.Select(&docs, `
		SELECT title, content FROM documents WHERE title ILIKE '%' || $1 || '%' OR content ILIKE '%' || $1 || '%' LIMIT 5
	`, query)
	return docs, err
}

var _ = time.Now // used elsewhere
