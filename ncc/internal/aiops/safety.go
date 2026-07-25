package aiops

import (
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type SafetyLevel string

const (
	SafetyReadOnly  SafetyLevel = "read_only"
	SafetyRecommend SafetyLevel = "recommend"
	SafetySimulate  SafetyLevel = "simulate"
	SafetyAssisted  SafetyLevel = "assisted"
)

type RiskLevel string

const (
	RiskNone     RiskLevel = "none"
	RiskLow      RiskLevel = "low"
	RiskMedium   RiskLevel = "medium"
	RiskHigh     RiskLevel = "high"
	RiskCritical RiskLevel = "critical"
)

type SafetyEngine struct {
	db *sqlx.DB
}

func NewSafetyEngine(db *sqlx.DB) *SafetyEngine {
	db.Exec(`CREATE TABLE IF NOT EXISTS ai_approvals (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		session_id UUID REFERENCES ai_sessions(id),
		action_type VARCHAR(100) NOT NULL,
		target_entity VARCHAR(255) NOT NULL,
		risk_level VARCHAR(20) NOT NULL,
		status VARCHAR(20) DEFAULT 'pending',
		reason TEXT DEFAULT '',
		created_at TIMESTAMPTZ DEFAULT NOW(),
		resolved_at TIMESTAMPTZ
	)`)
	return &SafetyEngine{db: db}
}

var actionRiskMap = map[string]RiskLevel{
	"restart_service":      RiskHigh,
	"stop_service":         RiskCritical,
	"deploy_application":   RiskHigh,
	"rollback_deployment":  RiskMedium,
	"scale_service":        RiskMedium,
	"create_tunnel":        RiskLow,
	"delete_tunnel":        RiskHigh,
	"rotate_certificate":   RiskLow,
	"modify_firewall":      RiskCritical,
	"database_migration":   RiskCritical,
	"delete_server":        RiskCritical,
	"provision_server":     RiskMedium,
}

func (se *SafetyEngine) ClassifyRisk(action string) RiskLevel {
	action = strings.ToLower(strings.TrimSpace(action))

	for pattern, risk := range actionRiskMap {
		if strings.Contains(action, pattern) {
			return risk
		}
	}

	if strings.Contains(action, "restart") || strings.Contains(action, "delete") || strings.Contains(action, "stop") {
		return RiskHigh
	}
	if strings.Contains(action, "deploy") || strings.Contains(action, "migrate") {
		return RiskHigh
	}
	if strings.Contains(action, "start") || strings.Contains(action, "scale") || strings.Contains(action, "update") {
		return RiskMedium
	}

	return RiskLow
}

func (se *SafetyEngine) ValidateAction(action string, safetyLevel SafetyLevel, userRole string) (bool, string) {
	risk := se.ClassifyRisk(action)

	switch safetyLevel {
	case SafetyReadOnly:
		return false, "AI is in read-only mode. Actions cannot be executed."
	case SafetyRecommend:
		if risk == RiskCritical {
			return false, fmt.Sprintf("Critical actions require human approval. This action is classified as %s.", risk)
		}
		if risk == RiskHigh {
			return false, fmt.Sprintf("High-risk actions require human approval. This action is classified as %s.", risk)
		}
		return true, ""
	case SafetySimulate:
		if risk == RiskCritical {
			return false, "Can only simulate. Critical actions are blocked."
		}
		return true, ""
	case SafetyAssisted:
		return true, ""
	default:
		return false, "Unknown safety level"
	}
}

func (se *SafetyEngine) RequireApprovalFor(risk RiskLevel) bool {
	return risk == RiskHigh || risk == RiskCritical
}

func (se *SafetyEngine) CreateApprovalRequest(sessionID, actionType, targetEntity string, risk RiskLevel) (string, error) {
	var id string
	err := se.db.Get(&id, `INSERT INTO ai_approvals (session_id, action_type, target_entity, risk_level) VALUES ($1,$2,$3,$4) RETURNING id`,
		sessionID, actionType, targetEntity, string(risk))
	if err != nil {
		return "", err
	}
	log.Info().Str("action", actionType).Str("entity", targetEntity).Str("risk", string(risk)).Msg("AI approval request created")
	return id, nil
}

func (se *SafetyEngine) GetPendingApprovals() ([]map[string]interface{}, error) {
	var approvals []map[string]interface{}
	rows, err := se.db.Queryx(`SELECT id, action_type, target_entity, risk_level, status, reason, created_at FROM ai_approvals WHERE status = 'pending' ORDER BY created_at DESC LIMIT 20`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		row := map[string]interface{}{}
		rows.MapScan(row)
		approvals = append(approvals, row)
	}
	return approvals, nil
}

func (se *SafetyEngine) ResolveApproval(id, status, reason string) error {
	_, err := se.db.Exec(`UPDATE ai_approvals SET status=$1, reason=$2, resolved_at=NOW() WHERE id=$3`, status, reason, id)
	return err
}
