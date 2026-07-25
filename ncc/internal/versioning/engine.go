package versioning

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

type ChangeRecord struct {
	ID         string          `json:"id" db:"id"`
	EntityID   string          `json:"entity_id" db:"entity_id"`
	EntityType string          `json:"entity_type" db:"entity_type"`
	Version    int             `json:"version" db:"version"`
	Field      string          `json:"field" db:"field"`
	OldValue   json.RawMessage `json:"old_value" db:"old_value"`
	NewValue   json.RawMessage `json:"new_value" db:"new_value"`
	ChangedBy  string          `json:"changed_by" db:"changed_by"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
}

type Diff struct {
	EntityID    string      `json:"entity_id"`
	VersionFrom int         `json:"version_from"`
	VersionTo   int         `json:"version_to"`
	Changes     []FieldDiff `json:"changes"`
}

type FieldDiff struct {
	Field     string `json:"field"`
	OldValue  string `json:"old_value"`
	NewValue  string `json:"new_value"`
	ChangedBy string `json:"changed_by"`
	When      string `json:"when"`
}

type TimelineEntry struct {
	Timestamp  string `json:"timestamp"`
	EntityID   string `json:"entity_id"`
	EntityType string `json:"entity_type"`
	Action     string `json:"action"`
	Detail     string `json:"detail"`
	ChangedBy  string `json:"changed_by"`
}

type Engine struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Engine {
	db.Exec(`CREATE TABLE IF NOT EXISTS config_changes (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		entity_id VARCHAR(255) NOT NULL,
		entity_type VARCHAR(50) NOT NULL,
		version INT NOT NULL,
		field VARCHAR(100) NOT NULL,
		old_value JSONB DEFAULT 'null',
		new_value JSONB DEFAULT 'null',
		changed_by VARCHAR(100) DEFAULT 'system',
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_config_changes_entity ON config_changes(entity_id, version)`)
	return &Engine{db: db}
}

func (e *Engine) RecordChange(entityID, entityType, field, oldVal, newVal, changedBy string, version int) {
	e.db.Exec(`INSERT INTO config_changes (entity_id, entity_type, version, field, old_value, new_value, changed_by) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		entityID, entityType, version, field, oldVal, newVal, changedBy)
}

func (e *Engine) GetHistory(entityID string, limit int) ([]ChangeRecord, error) {
	if limit == 0 { limit = 50 }
	var records []ChangeRecord
	err := e.db.Select(&records, `SELECT * FROM config_changes WHERE entity_id=$1 ORDER BY version DESC, created_at DESC LIMIT $2`, entityID, limit)
	return records, err
}

func (e *Engine) GetDiff(entityID string, from, to int) (*Diff, error) {
	var records []ChangeRecord
	err := e.db.Select(&records, `SELECT * FROM config_changes WHERE entity_id=$1 AND version >= $2 AND version <= $3 ORDER BY version ASC`, entityID, from, to)
	if err != nil { return nil, err }
	diff := &Diff{EntityID: entityID, VersionFrom: from, VersionTo: to}
	for _, r := range records {
		diff.Changes = append(diff.Changes, FieldDiff{
			Field: r.Field, OldValue: string(r.OldValue), NewValue: string(r.NewValue),
			ChangedBy: r.ChangedBy, When: r.CreatedAt.Format(time.RFC3339),
		})
	}
	return diff, nil
}

func (e *Engine) GetGlobalTimeline(limit int) ([]TimelineEntry, error) {
	if limit == 0 { limit = 100 }
	var entries []TimelineEntry
	type row struct {
		EntityID, EntityType, Field, ChangedBy string
		CreatedAt time.Time `db:"created_at"`
	}
	var rows []row
	e.db.Select(&rows, `SELECT entity_id, entity_type, field, changed_by, created_at FROM config_changes ORDER BY created_at DESC LIMIT $1`, limit)
	for _, r := range rows {
		entries = append(entries, TimelineEntry{Timestamp: r.CreatedAt.Format(time.RFC3339), EntityID: r.EntityID, EntityType: r.EntityType, Action: "config_change", Detail: r.Field, ChangedBy: r.ChangedBy})
	}
	type depRow struct{ ID, Version, Status string; CreatedAt time.Time `db:"created_at"` }
	var deps []depRow
	e.db.Select(&deps, `SELECT id::text, version, status, created_at FROM deployments ORDER BY created_at DESC LIMIT $1`, limit)
	for _, d := range deps {
		entries = append(entries, TimelineEntry{Timestamp: d.CreatedAt.Format(time.RFC3339), EntityID: d.ID, EntityType: "deployment", Action: d.Status, Detail: "version " + d.Version})
	}
	return entries, nil
}

func (e *Engine) Routes() func(chi.Router) {
	eng := e
	return func(r chi.Router) {
		r.Get("/history/{entityID}", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "entityID")
			records, _ := eng.GetHistory(id, 50)
			respond(w, 200, map[string]interface{}{"data": records})
		})
		r.Get("/diff/{entityID}", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "entityID")
			from := parseIntDef(r.URL.Query().Get("from"), 1)
			to := parseIntDef(r.URL.Query().Get("to"), 0)
			diff, _ := eng.GetDiff(id, from, to)
			respond(w, 200, map[string]interface{}{"data": diff})
		})
		r.Get("/timeline", func(w http.ResponseWriter, r *http.Request) {
			entries, _ := eng.GetGlobalTimeline(100)
			respond(w, 200, map[string]interface{}{"data": entries})
		})
	}
}

func parseIntDef(s string, def int) int { if s == "" { return def }; v := 0; fmt.Sscanf(s, "%d", &v); return v }

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
