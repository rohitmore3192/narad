package state

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type DriftAction string

const (
	ActionRestart   DriftAction = "restart"
	ActionRecreate  DriftAction = "recreate"
	ActionFailover  DriftAction = "failover"
	ActionNotify    DriftAction = "notify_only"
)

type RepairPolicy struct {
	Enabled             bool        `json:"enabled"`
	MaxRepairsPerHour   int         `json:"max_repairs_per_hour"`
	CooldownSeconds     int         `json:"cooldown_seconds"`
	EscalationAfterFail int         `json:"escalation_after_fail"`
	Strategy            DriftAction `json:"strategy"`
}

type EntityState struct {
	EntityID   string                 `json:"entity_id"`
	EntityType string                 `json:"entity_type"`
	Desired    map[string]interface{} `json:"desired"`
	Actual     map[string]interface{} `json:"actual"`
}

type Drift struct {
	ID          int64     `json:"id" db:"id"`
	EntityID    string    `json:"entity_id" db:"entity_id"`
	EntityType  string    `json:"entity_type" db:"entity_type"`
	DriftType   string    `json:"drift_type" db:"drift_type"`
	DesiredVal  string    `json:"desired_value" db:"desired_value"`
	ActualVal   string    `json:"actual_value" db:"actual_value"`
	AutoRepaired bool     `json:"auto_repaired" db:"auto_repaired"`
	RepairJobID string    `json:"repair_job_id" db:"repair_job_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type DesiredStateEngine struct {
	db        *sqlx.DB
	submitJob func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error)
	policies  map[string]RepairPolicy
	stopCh    chan struct{}
}

func New(db *sqlx.DB, submitJob func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error)) *DesiredStateEngine {
	db.Exec(`CREATE TABLE IF NOT EXISTS drift_events (
		id BIGSERIAL PRIMARY KEY,
		entity_id VARCHAR(255) NOT NULL,
		entity_type VARCHAR(50) NOT NULL,
		drift_type VARCHAR(50) NOT NULL,
		desired_value TEXT,
		actual_value TEXT,
		auto_repaired BOOLEAN DEFAULT false,
		repair_job_id VARCHAR(255),
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)

	return &DesiredStateEngine{
		db:        db,
		submitJob: submitJob,
		policies: map[string]RepairPolicy{
			"default": {Enabled: true, MaxRepairsPerHour: 3, CooldownSeconds: 300, EscalationAfterFail: 3, Strategy: ActionRestart},
		},
		stopCh: make(chan struct{}),
	}
}

func (dse *DesiredStateEngine) Start(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-dse.stopCh:
				return
			case <-ticker.C:
				dse.reconcile()
			}
		}
	}()
	log.Info().Dur("interval", interval).Msg("desired state engine started")
}

func (dse *DesiredStateEngine) Stop() {
	close(dse.stopCh)
}

func (dse *DesiredStateEngine) reconcile() {
	drifts, err := dse.DetectDrifts()
	if err != nil {
		log.Error().Err(err).Msg("drift detection failed")
		return
	}

	for _, drift := range drifts {
		dse.handleDrift(drift)
	}
}

func (dse *DesiredStateEngine) DetectDrifts() ([]EntityState, error) {
	var drifts []EntityState

	// Check PM2 processes: desired online but actual stopped
	rows, err := dse.db.Query(`
		SELECT p.name, p.server_id, 'pm2_process', p.status, 'online'
		FROM pm2_processes p
		WHERE p.status = 'stopped' OR p.status = 'errored'
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var name, serverID, entityType, actual, desired string
		rows.Scan(&name, &serverID, &entityType, &actual, &desired)
		drifts = append(drifts, EntityState{
			EntityID:   name,
			EntityType: entityType,
			Desired:    map[string]interface{}{"status": desired},
			Actual:     map[string]interface{}{"status": actual},
		})
	}

	// Check tunnels: desired established but actual failed
	tunRows, _ := dse.db.Query(`
		SELECT id, 'tunnel', status, 'established'
		FROM tunnels WHERE status IN ('failed', 'degraded')
	`)
	if tunRows != nil {
		defer tunRows.Close()
		for tunRows.Next() {
			var id, etype, actual, desired string
			tunRows.Scan(&id, &etype, &actual, &desired)
			drifts = append(drifts, EntityState{
				EntityID:   id,
				EntityType: etype,
				Desired:    map[string]interface{}{"status": desired},
				Actual:     map[string]interface{}{"status": actual},
			})
		}
	}

	return drifts, nil
}

func (dse *DesiredStateEngine) handleDrift(drift EntityState) {
	policy := dse.policies["default"]
	if !policy.Enabled {
		return
	}

	dse.db.Exec(`INSERT INTO drift_events (entity_id, entity_type, drift_type, desired_value, actual_value)
		VALUES ($1, $2, 'status_mismatch', $3, $4)`,
		drift.EntityID, drift.EntityType,
		fmt.Sprintf("%v", drift.Desired),
		fmt.Sprintf("%v", drift.Actual),
	)

	log.Warn().Str("entity", drift.EntityID).Str("type", drift.EntityType).Msg("drift detected")

	if policy.Strategy == ActionNotify {
		return
	}

	var jobType, serverID string
	switch drift.EntityType {
	case "pm2_process":
		jobType = "restart"
	case "tunnel":
		jobType = "tunnel_repair"
	}

	if jobType != "" && dse.submitJob != nil {
		jobID, err := dse.submitJob(jobType, drift.EntityType, drift.EntityID, serverID, map[string]string{"reason": "drift_auto_repair"})
		if err != nil {
			log.Error().Err(err).Str("entity", drift.EntityID).Msg("failed to submit repair job")
			return
		}
		dse.db.Exec(`UPDATE drift_events SET auto_repaired=true, repair_job_id=$1 WHERE entity_id=$2`, jobID, drift.EntityID)
		log.Info().Str("entity", drift.EntityID).Str("job_id", jobID).Msg("auto-repair job submitted")
	}
}

func (dse *DesiredStateEngine) SetPolicy(entityType string, policy RepairPolicy) {
	dse.policies[entityType] = policy
}

func (dse *DesiredStateEngine) GetDrifts() ([]Drift, error) {
	var drifts []Drift
	err := dse.db.Select(&drifts, `SELECT * FROM drift_events ORDER BY created_at DESC LIMIT 100`)
	return drifts, err
}

// SetDesired marks what the desired state should be for an entity.
func (dse *DesiredStateEngine) SetDesired(entityID, entityType string, desired map[string]interface{}) error {
	_, err := dse.db.Exec(`
		INSERT INTO registry_entities (id, entity_type, entity_name, metadata)
		VALUES ($1, $2, $3, $4::jsonb)
		ON CONFLICT (id) DO UPDATE SET metadata = registry_entities.metadata || $4::jsonb
	`, entityID, entityType, entityID, fmt.Sprintf(`{"desired_state": %v}`, desired))
	return err
}

// ReconcileEntity manually triggers reconciliation for a single entity.
func (dse *DesiredStateEngine) ReconcileEntity(ctx context.Context, entityID string) error {
	drifts, err := dse.DetectDrifts()
	if err != nil {
		return err
	}
	for _, d := range drifts {
		if d.EntityID == entityID {
			dse.handleDrift(d)
			return nil
		}
	}
	return nil
}
