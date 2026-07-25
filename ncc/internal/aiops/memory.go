package aiops

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

type MemoryManager struct {
	db *sqlx.DB
}

func NewMemoryManager(db *sqlx.DB) *MemoryManager {
	return &MemoryManager{db: db}
}

func (m *MemoryManager) CreateSession(title string) (string, error) {
	var id string
	err := m.db.Get(&id, `INSERT INTO ai_sessions (title, status) VALUES ($1, 'active') RETURNING id`, title)
	return id, err
}

func (m *MemoryManager) SaveMessage(sessionID, role, content string) error {
	_, err := m.db.Exec(`INSERT INTO ai_messages (session_id, role, content) VALUES ($1,$2,$3)`, sessionID, role, content)
	if err == nil {
		m.db.Exec(`UPDATE ai_sessions SET message_count = message_count + 1, last_active_at = NOW() WHERE id = $1`, sessionID)
	}
	return err
}

func (m *MemoryManager) GetConversation(sessionID string, limit int) ([]map[string]interface{}, error) {
	if limit == 0 {
		limit = 30
	}
	var messages []map[string]interface{}
	rows, err := m.db.Queryx(`SELECT role, content, created_at FROM ai_messages WHERE session_id=$1 ORDER BY created_at DESC LIMIT $2`, sessionID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		row := map[string]interface{}{}
		rows.MapScan(row)
		messages = append(messages, row)
	}
	return messages, nil
}

func (m *MemoryManager) GetSession(id string) (map[string]interface{}, error) {
	var session map[string]interface{}
	row := m.db.QueryRowx(`SELECT id, title, status, message_count, created_at, last_active_at FROM ai_sessions WHERE id=$1`, id)
	err := row.MapScan(session)
	return session, err
}

func (m *MemoryManager) ListSessions(limit int) ([]map[string]interface{}, error) {
	if limit == 0 {
		limit = 20
	}
	var sessions []map[string]interface{}
	rows, err := m.db.Queryx(`SELECT id, title, status, message_count, created_at, last_active_at FROM ai_sessions ORDER BY last_active_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		row := map[string]interface{}{}
		rows.MapScan(row)
		sessions = append(sessions, row)
	}
	return sessions, nil
}

func (m *MemoryManager) DeleteSession(id string) error {
	m.db.Exec(`DELETE FROM ai_messages WHERE session_id=$1`, id)
	_, err := m.db.Exec(`DELETE FROM ai_sessions WHERE id=$1`, id)
	return err
}

func (m *MemoryManager) CleanupExpired(ttl time.Duration) {
	m.db.Exec(`DELETE FROM ai_sessions WHERE last_active_at < NOW() - $1 AND status != 'saved'`, fmt.Sprintf("%d seconds", int(ttl.Seconds())))
}

func (m *MemoryManager) SaveAnalysis(sessionID, agentName, query string, findings, recommendations, risks, evidence []byte, confidence float64) error {
	_, err := m.db.Exec(`INSERT INTO ai_analyses (session_id, agent_name, query, findings, recommendations, risks, evidence, confidence) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		sessionID, agentName, query, findings, recommendations, risks, evidence, confidence)
	return err
}
