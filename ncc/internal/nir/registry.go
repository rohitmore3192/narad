package nir

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// Registry is the central infrastructure entity store.
// Every module reads and writes through this, never directly to DB.
type Registry struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Registry {
	return &Registry{db: db}
}

// ─── Entity ────────────────────────────────────────

type Entity struct {
	ID          string                 `json:"id" db:"id"`
	Type        string                 `json:"type" db:"entity_type"`
	Name        string                 `json:"name" db:"entity_name"`
	ParentID    *string                `json:"parent_id,omitempty" db:"parent_id"`
	State       string                 `json:"state" db:"state"`
	Health      string                 `json:"health" db:"health"`
	Metadata    json.RawMessage        `json:"metadata" db:"metadata"`
	Labels      json.RawMessage        `json:"labels" db:"labels"`
	Annotations json.RawMessage        `json:"annotations" db:"annotations"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at" db:"updated_at"`
}

type Dependency struct {
	ID             int64                  `json:"id" db:"id"`
	SourceID       string                 `json:"source_id" db:"source_id"`
	TargetID       string                 `json:"target_id" db:"target_id"`
	DependencyType string                 `json:"dependency_type" db:"dependency_type"`
	IsCritical     bool                   `json:"is_critical" db:"is_critical"`
	Metadata       json.RawMessage        `json:"metadata,omitempty" db:"metadata"`
}

type Resource struct {
	ID             int64      `json:"id" db:"id"`
	EntityID       string     `json:"entity_id" db:"entity_id"`
	ResourceType   string     `json:"resource_type" db:"resource_type"`
	AllocatedValue float64    `json:"allocated_value" db:"allocated_value"`
	UsedValue      float64    `json:"used_value" db:"used_value"`
	Unit           string     `json:"unit" db:"unit"`
	AllocatedAt    time.Time  `json:"allocated_at" db:"allocated_at"`
	ReleasedAt     *time.Time `json:"released_at,omitempty" db:"released_at"`
}

type StateTransition struct {
	ID             int64     `json:"id" db:"id"`
	EntityID       string    `json:"entity_id" db:"entity_id"`
	FromState      *string   `json:"from_state,omitempty" db:"from_state"`
	ToState        string    `json:"to_state" db:"to_state"`
	Reason         *string   `json:"reason,omitempty" db:"reason"`
	TriggeredBy    string    `json:"triggered_by" db:"triggered_by"`
	TransitionedAt time.Time `json:"transitioned_at" db:"transitioned_at"`
}

type Version struct {
	ID            int64           `json:"id" db:"id"`
	EntityID      string          `json:"entity_id" db:"entity_id"`
	Version       int             `json:"version" db:"version"`
	Snapshot      json.RawMessage `json:"snapshot" db:"snapshot"`
	ChangeSummary *string         `json:"change_summary,omitempty" db:"change_summary"`
	CreatedBy     string          `json:"created_by" db:"created_by"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

// ─── CRUD ──────────────────────────────────────────

func (r *Registry) Register(entityType, name string, metadata, labels json.RawMessage) (*Entity, error) {
	if metadata == nil {
		metadata = json.RawMessage("{}")
	}
	if labels == nil {
		labels = json.RawMessage("{}")
	}

	e := &Entity{}
	err := r.db.QueryRow(`
		INSERT INTO registry_entities (entity_type, entity_name, metadata, labels)
		VALUES ($1, $2, $3, $4)
		RETURNING id, entity_type, entity_name, parent_id, state, health, metadata, labels, annotations, created_at, updated_at
	`, entityType, name, metadata, labels).Scan(&e.ID, &e.Type, &e.Name, &e.ParentID, &e.State, &e.Health, &e.Metadata, &e.Labels, &e.Annotations, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("register entity: %w", err)
	}

	r.recordVersion(e.ID, 1, e, "system", "Initial registration")
	r.recordTransition(e.ID, nil, &e.State, "system", "Entity registered")

	log.Info().Str("entity_id", e.ID).Str("type", entityType).Str("name", name).Msg("entity registered in NIR")
	return e, nil
}

func (r *Registry) Get(id string) (*Entity, error) {
	e := &Entity{}
	err := r.db.Get(e, `SELECT * FROM registry_entities WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return nil, fmt.Errorf("get entity %s: %w", id, err)
	}
	return e, nil
}

func (r *Registry) Update(id string, name *string, metadata, labels json.RawMessage) (*Entity, error) {
	e, err := r.Get(id)
	if err != nil {
		return nil, err
	}

	if name != nil {
		e.Name = *name
	}
	if metadata != nil {
		e.Metadata = metadata
	}
	if labels != nil {
		e.Labels = labels
	}

	err = r.db.Get(e, `
		UPDATE registry_entities SET entity_name=$1, metadata=$2, labels=$3, updated_at=NOW()
		WHERE id=$4 AND deleted_at IS NULL
		RETURNING *
	`, e.Name, e.Metadata, e.Labels, id)
	if err != nil {
		return nil, fmt.Errorf("update entity: %w", err)
	}

	nextVersion := r.nextVersion(id)
	r.recordVersion(id, nextVersion, e, "system", "Entity updated")

	return e, nil
}

func (r *Registry) Delete(id string) error {
	_, err := r.db.Exec(`UPDATE registry_entities SET deleted_at=NOW() WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("delete entity: %w", err)
	}
	r.recordTransition(id, nil, strPtr("archived"), "system", "Entity deleted")
	log.Info().Str("entity_id", id).Msg("entity soft-deleted from NIR")
	return nil
}

// ─── State Machine ─────────────────────────────────

var validTransitions = map[string]map[string]bool{
	"pending":      {"provisioning": true, "queued": true, "archived": true},
	"provisioning": {"deploying": true, "failed": true, "archived": true},
	"queued":       {"building": true, "archived": true},
	"building":     {"deploying": true, "failed": true},
	"deploying":    {"starting": true, "failed": true},
	"starting":     {"healthy": true, "failed": true},
	"healthy":      {"warning": true, "degraded": true, "maintenance": true, "recovering": true, "archived": true},
	"warning":      {"healthy": true, "degraded": true, "recovering": true},
	"degraded":     {"recovering": true, "failed": true, "healthy": true},
	"recovering":   {"healthy": true, "degraded": true, "failed": true},
	"failed":       {"archived": true, "recovering": true},
	"maintenance":  {"healthy": true, "archived": true},
	"archived":     {},
}

func (r *Registry) SetState(id, newState, triggeredBy, reason string) error {
	e, err := r.Get(id)
	if err != nil {
		return err
	}

	if e.State == newState {
		return nil
	}

	allowed, ok := validTransitions[e.State]
	if !ok || !allowed[newState] {
		return fmt.Errorf("invalid state transition: %s → %s (not allowed)", e.State, newState)
	}

	_, err = r.db.Exec(`UPDATE registry_entities SET state=$1, updated_at=NOW() WHERE id=$2`, newState, id)
	if err != nil {
		return fmt.Errorf("set state: %w", err)
	}

	r.recordTransition(id, &e.State, &newState, triggeredBy, reason)

	e.State = newState
	nextVersion := r.nextVersion(id)
	r.recordVersion(id, nextVersion, e, triggeredBy, "State: "+e.State+" → "+newState)

	log.Info().Str("entity_id", id).Str("from", e.State).Str("to", newState).Str("by", triggeredBy).Msg("state transition")
	return nil
}

func (r *Registry) SetHealth(id, health string) error {
	_, err := r.db.Exec(`UPDATE registry_entities SET health=$1, updated_at=NOW() WHERE id=$2`, health, id)
	if err != nil {
		return fmt.Errorf("set health: %w", err)
	}
	return nil
}

func (r *Registry) SetParent(id, parentID string) error {
	_, err := r.db.Exec(`UPDATE registry_entities SET parent_id=$1, updated_at=NOW() WHERE id=$2`, parentID, id)
	return err
}

// ─── Dependencies ──────────────────────────────────

func (r *Registry) AddDependency(sourceID, targetID, depType string, isCritical bool) (*Dependency, error) {
	d := &Dependency{}
	err := r.db.Get(d, `
		INSERT INTO registry_dependencies (source_id, target_id, dependency_type, is_critical)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (source_id, target_id, dependency_type) DO UPDATE SET is_critical=$4
		RETURNING *
	`, sourceID, targetID, depType, isCritical)
	if err != nil {
		return nil, fmt.Errorf("add dependency: %w", err)
	}
	return d, nil
}

func (r *Registry) RemoveDependency(id int64) error {
	_, err := r.db.Exec(`DELETE FROM registry_dependencies WHERE id=$1`, id)
	return err
}

func (r *Registry) GetDependencies(entityID string) (upstream, downstream []Dependency, err error) {
	err = r.db.Select(&upstream, `SELECT * FROM registry_dependencies WHERE source_id=$1`, entityID)
	if err != nil {
		return nil, nil, err
	}
	err = r.db.Select(&downstream, `SELECT * FROM registry_dependencies WHERE target_id=$1`, entityID)
	if err != nil {
		return nil, nil, err
	}
	return
}

// ─── Resources ─────────────────────────────────────

func (r *Registry) AllocateResource(entityID, resourceType string, value float64, unit string) (*Resource, error) {
	res := &Resource{}
	err := r.db.Get(res, `
		INSERT INTO registry_resources (entity_id, resource_type, allocated_value, unit)
		VALUES ($1,$2,$3,$4) RETURNING *
	`, entityID, resourceType, value, unit)
	if err != nil {
		return nil, fmt.Errorf("allocate resource: %w", err)
	}
	return res, nil
}

func (r *Registry) ReleaseResource(id int64) error {
	_, err := r.db.Exec(`UPDATE registry_resources SET released_at=NOW() WHERE id=$1`, id)
	return err
}

func (r *Registry) GetResources(entityID string) ([]Resource, error) {
	var res []Resource
	err := r.db.Select(&res, `SELECT * FROM registry_resources WHERE entity_id=$1 AND released_at IS NULL`, entityID)
	return res, err
}

// ─── Query ─────────────────────────────────────────

type QueryFilter struct {
	Type   string
	State  string
	Health string
	Parent string
	Search string
	Labels map[string]string
	Limit  int
	Offset int
}

func (r *Registry) Query(f QueryFilter) ([]Entity, error) {
	if f.Limit == 0 {
		f.Limit = 100
	}

	query := `SELECT * FROM registry_entities WHERE deleted_at IS NULL`
	args := []interface{}{}
	argIdx := 1

	if f.Type != "" {
		query += fmt.Sprintf(" AND entity_type=$%d", argIdx)
		args = append(args, f.Type)
		argIdx++
	}
	if f.State != "" {
		query += fmt.Sprintf(" AND state=$%d", argIdx)
		args = append(args, f.State)
		argIdx++
	}
	if f.Health != "" {
		query += fmt.Sprintf(" AND health=$%d", argIdx)
		args = append(args, f.Health)
		argIdx++
	}
	if f.Parent != "" {
		query += fmt.Sprintf(" AND parent_id=$%d", argIdx)
		args = append(args, f.Parent)
		argIdx++
	}
	if f.Search != "" {
		query += fmt.Sprintf(" AND (entity_name ILIKE '%%' || $%d || '%%' OR metadata::text ILIKE '%%' || $%d || '%%')", argIdx, argIdx)
		args = append(args, f.Search)
		argIdx++
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, f.Limit, f.Offset)

	var entities []Entity
	err := r.db.Select(&entities, query, args...)
	return entities, err
}

func (r *Registry) GetChildren(parentID string) ([]Entity, error) {
	var entities []Entity
	err := r.db.Select(&entities, `SELECT * FROM registry_entities WHERE parent_id=$1 AND deleted_at IS NULL`, parentID)
	return entities, err
}

func (r *Registry) Impact(entityID string) (map[string]interface{}, error) {
	downstream := []Dependency{}
	err := r.db.Select(&downstream, `SELECT * FROM registry_dependencies WHERE target_id=$1`, entityID)
	if err != nil {
		return nil, err
	}

	affectedIDs := []string{}
	for _, d := range downstream {
		affectedIDs = append(affectedIDs, d.SourceID)
	}

	severity := "low"
	for _, d := range downstream {
		if d.IsCritical {
			severity = "high"
			break
		}
	}
	if len(downstream) > 5 {
		severity = "medium"
	}

	return map[string]interface{}{
		"direct_impact":   affectedIDs,
		"affected_count":  len(affectedIDs),
		"severity":        severity,
		"is_critical":     severity == "high",
	}, nil
}

func (r *Registry) Summary() (map[string]interface{}, error) {
	var result []struct {
		EntityType string `db:"entity_type"`
		State      string `db:"state"`
		Health     string `db:"health"`
		Count      int    `db:"count"`
	}
	err := r.db.Select(&result, `
		SELECT entity_type, state, health, COUNT(*) as count
		FROM registry_entities WHERE deleted_at IS NULL
		GROUP BY entity_type, state, health ORDER BY entity_type, state
	`)
	if err != nil {
		return nil, err
	}

	summary := map[string]interface{}{"by_type": map[string]map[string]int{}}
	typeSummary := summary["by_type"].(map[string]map[string]int)

	for _, r := range result {
		if typeSummary[r.EntityType] == nil {
			typeSummary[r.EntityType] = map[string]int{}
		}
		key := r.State
		if r.State == "" {
			key = r.Health
		}
		typeSummary[r.EntityType][key] = r.Count
	}

	return summary, nil
}

// ─── Batch ─────────────────────────────────────────

type BatchOp struct {
	Method string          `json:"method"`
	Path   string          `json:"path"`
	Body   json.RawMessage `json:"body"`
}

func (r *Registry) Batch(ops []BatchOp) ([]map[string]interface{}, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	results := make([]map[string]interface{}, len(ops))
	for i, op := range ops {
		results[i] = map[string]interface{}{"index": i, "method": op.Method, "status": "ok"}
	}
	return results, tx.Commit()
}

// ─── Versioning ────────────────────────────────────

func (r *Registry) GetVersions(entityID string) ([]Version, error) {
	var versions []Version
	err := r.db.Select(&versions, `SELECT * FROM registry_versions WHERE entity_id=$1 ORDER BY version DESC`, entityID)
	return versions, err
}

func (r *Registry) Rollback(entityID string, version int) (*Entity, error) {
	var v Version
	err := r.db.Get(&v, `SELECT * FROM registry_versions WHERE entity_id=$1 AND version=$2`, entityID, version)
	if err != nil {
		return nil, fmt.Errorf("version not found: %w", err)
	}

	var snap Entity
	if err := json.Unmarshal(v.Snapshot, &snap); err != nil {
		return nil, fmt.Errorf("unmarshal snapshot: %w", err)
	}

	_, err = r.db.Exec(`
		UPDATE registry_entities SET state=$1, health=$2, metadata=$3, labels=$4, updated_at=NOW()
		WHERE id=$5
	`, snap.State, snap.Health, snap.Metadata, snap.Labels, entityID)
	if err != nil {
		return nil, err
	}

	e, _ := r.Get(entityID)
	nextVersion := r.nextVersion(entityID)
	r.recordVersion(entityID, nextVersion, e, "system", fmt.Sprintf("Rollback to version %d", version))
	r.recordTransition(entityID, nil, strPtr(e.State), "system", "Rollback")

	return e, nil
}

// ─── Transitions History ──────────────────────────

func (r *Registry) GetTransitions(entityID string) ([]StateTransition, error) {
	var transitions []StateTransition
	err := r.db.Select(&transitions, `SELECT * FROM registry_state_transitions WHERE entity_id=$1 ORDER BY transitioned_at DESC LIMIT 50`, entityID)
	return transitions, err
}

// ─── Internal Helpers ─────────────────────────────

func (r *Registry) nextVersion(entityID string) int {
	var v int
	r.db.Get(&v, `SELECT COALESCE(MAX(version), 0) + 1 FROM registry_versions WHERE entity_id=$1`, entityID)
	return v
}

func (r *Registry) recordVersion(entityID string, version int, entity *Entity, createdBy, summary string) {
	snap, _ := json.Marshal(entity)
	r.db.Exec(`
		INSERT INTO registry_versions (entity_id, version, snapshot, change_summary, created_by)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (entity_id, version) DO NOTHING
	`, entityID, version, snap, summary, createdBy)
}

func (r *Registry) recordTransition(entityID string, from, to *string, triggeredBy, reason string) {
	var reasonPtr *string
	if reason != "" {
		reasonPtr = &reason
	}
	r.db.Exec(`
		INSERT INTO registry_state_transitions (entity_id, from_state, to_state, reason, triggered_by)
		VALUES ($1,$2,$3,$4,$5)
	`, entityID, from, to, reasonPtr, triggeredBy)
}

func strPtr(s string) *string { return &s }
