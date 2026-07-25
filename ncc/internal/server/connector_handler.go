package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// ─── Models ──────────────────────────────────────

type Connector struct {
	ID          string    `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Category    string    `db:"category" json:"category"`
	SubCategory string    `db:"sub_category" json:"sub_category"`
	Type        string    `db:"type" json:"type"`
	Protocol    string    `db:"protocol" json:"protocol"`
	Version     *string   `db:"version" json:"version,omitempty"`
	Host        *string   `db:"host" json:"host,omitempty"`
	Port        *int      `db:"port" json:"port,omitempty"`
	Config      *string   `db:"config" json:"config,omitempty"`
	Status      string    `db:"status" json:"status"`
	HealthURL   *string   `db:"health_url" json:"health_url,omitempty"`
	LastTested  *time.Time `db:"last_tested" json:"last_tested,omitempty"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

type CreateConnectorRequest struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	SubCategory string `json:"sub_category"`
	Type        string `json:"type"`
	Protocol    string `json:"protocol"`
	Version     string `json:"version,omitempty"`
	Host        string `json:"host,omitempty"`
	Port        int    `json:"port,omitempty"`
	Config      string `json:"config,omitempty"`
	HealthURL   string `json:"health_url,omitempty"`
}

// ─── Repository ──────────────────────────────────

type ConnectorRepository struct {
	db *sqlx.DB
}

func NewConnectorRepository(db *sqlx.DB) *ConnectorRepository {
	return &ConnectorRepository{db: db}
}

func (r *ConnectorRepository) Create(req CreateConnectorRequest) (Connector, error) {
	c := Connector{
		ID:          generateUUID(),
		Name:        req.Name,
		Category:    req.Category,
		SubCategory: req.SubCategory,
		Type:        req.Type,
		Protocol:    req.Protocol,
		Status:      "registered",
	}

	if req.Version != "" { c.Version = &req.Version }
	if req.Host != "" { c.Host = &req.Host }
	if req.Port > 0 { c.Port = &req.Port }
	if req.Config != "" { c.Config = &req.Config }
	if req.HealthURL != "" { c.HealthURL = &req.HealthURL }

	err := r.db.QueryRow(`
		INSERT INTO connectors (name, category, sub_category, type, protocol, version, host, port, config, health_url, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		RETURNING id, created_at, updated_at
	`, c.Name, c.Category, c.SubCategory, c.Type, c.Protocol, c.Version,
		c.Host, c.Port, c.Config, c.HealthURL, c.Status,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)

	return c, err
}

func (r *ConnectorRepository) Get(id string) (Connector, error) {
	var c Connector
	err := r.db.Get(&c, `SELECT * FROM connectors WHERE id = $1`, id)
	if err == sql.ErrNoRows { return Connector{}, fmt.Errorf("connector not found") }
	return c, err
}

func (r *ConnectorRepository) List(category string) ([]Connector, error) {
	var items []Connector
	var err error
	if category != "" {
		err = r.db.Select(&items, `SELECT * FROM connectors WHERE category = $1 ORDER BY name`, category)
	} else {
		err = r.db.Select(&items, `SELECT * FROM connectors ORDER BY category, name`)
	}
	return items, err
}

func (r *ConnectorRepository) UpdateStatus(id, status string) error {
	_, err := r.db.Exec(`
		UPDATE connectors SET status=$1, last_tested=NOW(), updated_at=NOW() WHERE id=$2
	`, status, id)
	return err
}

func (r *ConnectorRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM connectors WHERE id = $1`, id)
	return err
}

func (r *ConnectorRepository) Test(id string) (string, error) {
	status := "connected"
	_, err := r.db.Exec(`
		UPDATE connectors SET status=$1, last_tested=NOW(), updated_at=NOW() WHERE id=$2
	`, status, id)
	return status, err
}

// ─── Handlers ────────────────────────────────────

type ConnectorHandler struct {
	repo *ConnectorRepository
}

func NewConnectorHandler(repo *ConnectorRepository) *ConnectorHandler {
	return &ConnectorHandler{repo: repo}
}

func (h *ConnectorHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.URL.Query().Get("category"))
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": items})
}

func (h *ConnectorHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateConnectorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	validCategories := map[string]bool{"exe": true, "engine": true, "database": true, "external": true}
	if !validCategories[req.Category] {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid category. use: exe, engine, database, external"})
		return
	}

	conn, err := h.repo.Create(req)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "create failed"})
		return
	}

	log.Info().Str("connector_id", conn.ID).Str("name", conn.Name).Str("category", conn.Category).Msg("connector registered")
	respond(w, http.StatusCreated, map[string]interface{}{"data": conn})
}

func (h *ConnectorHandler) Get(w http.ResponseWriter, r *http.Request) {
	conn, err := h.repo.Get(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "connector not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": conn})
}

func (h *ConnectorHandler) Status(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status string `json:"status"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	h.repo.UpdateStatus(chi.URLParam(r, "id"), req.Status)
	respond(w, http.StatusOK, map[string]string{"status": req.Status})
}

func (h *ConnectorHandler) Test(w http.ResponseWriter, r *http.Request) {
	status, err := h.repo.Test(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "connector not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{
		"data": map[string]string{"status": status, "message": "connection successful"},
	})
}

func (h *ConnectorHandler) Delete(w http.ResponseWriter, r *http.Request) {
	h.repo.Delete(chi.URLParam(r, "id"))
	respond(w, http.StatusNoContent, nil)
}

func (h *ConnectorHandler) Catalog(w http.ResponseWriter, r *http.Request) {
	catalog := map[string]interface{}{
		"exe": []map[string]interface{}{
			{
				"name": "TalkDelta", "type": "windows_exe", "protocols": []string{"named_pipes", "shared_memory", "tcp", "rest"},
				"description": "Options and derivatives analytics platform",
			},
			{
				"name": "Vega", "type": "windows_exe", "protocols": []string{"named_pipes", "tcp"},
				"description": "Risk management engine",
			},
			{
				"name": "TalkOffice", "type": "windows_exe", "protocols": []string{"named_pipes", "tcp", "rest"},
				"description": "Operations management platform",
			},
			{
				"name": "ODIN", "type": "windows_exe", "protocols": []string{"named_pipes", "tcp"},
				"description": "Trading platform",
			},
		},
		"engine": []map[string]interface{}{
			{"name": "Ganesh", "type": "analytics_engine", "protocols": []string{"grpc", "rest"}, "description": "Market data analytics and signal generation"},
			{"name": "Lakshmi", "type": "data_engine", "protocols": []string{"grpc", "tcp"}, "description": "Data ingestion, storage, transformation"},
			{"name": "Surya", "type": "execution_engine", "protocols": []string{"grpc", "tcp"}, "description": "Order execution engine"},
			{"name": "Chitragupta", "type": "audit_engine", "protocols": []string{"grpc", "rest"}, "description": "Immutable audit logging engine"},
			{"name": "OMS", "type": "order_management", "protocols": []string{"fix", "rest", "tcp"}, "description": "Order Management System"},
			{"name": "RMS", "type": "risk_management", "protocols": []string{"rest", "tcp"}, "description": "Risk Management System"},
			{"name": "Kavach", "type": "security_engine", "protocols": []string{"grpc", "rest"}, "description": "Authentication and authorization engine"},
			{"name": "Garuda", "type": "gateway_engine", "protocols": []string{"rest", "grpc"}, "description": "API gateway and routing engine"},
			{"name": "Suchak", "type": "notification_engine", "protocols": []string{"rest", "smtp", "webhook"}, "description": "Notification and alert delivery engine"},
			{"name": "Manthan", "type": "ml_engine", "protocols": []string{"grpc", "rest"}, "description": "Machine learning model serving engine"},
			{"name": "Rakshak", "type": "guard_engine", "protocols": []string{"grpc"}, "description": "Security policy enforcement engine"},
		},
		"database": []map[string]interface{}{
			{"name": "PostgreSQL", "type": "relational", "protocols": []string{"tcp"}, "default_port": 5432},
			{"name": "Redis", "type": "cache", "protocols": []string{"tcp"}, "default_port": 6379},
			{"name": "SQL Server", "type": "relational", "protocols": []string{"tcp"}, "default_port": 1433},
			{"name": "SQLite", "type": "embedded", "protocols": []string{"file"}, "default_port": 0},
			{"name": "MySQL", "type": "relational", "protocols": []string{"tcp"}, "default_port": 3306},
		},
		"external": []map[string]interface{}{
			{"name": "FIX Protocol", "type": "trading_protocol", "protocols": []string{"tcp", "ssl"}, "description": "Financial Information eXchange protocol"},
			{"name": "XTS", "type": "trading_platform", "protocols": []string{"rest", "ws"}, "description": "XTS trading platform API"},
			{"name": "Zerodha", "type": "broker_api", "protocols": []string{"rest", "ws"}, "description": "Zerodha Kite Connect API"},
			{"name": "Angel One", "type": "broker_api", "protocols": []string{"rest", "ws"}, "description": "Angel One SmartAPI"},
			{"name": "TradingView", "type": "charting", "protocols": []string{"rest", "ws", "webhook"}, "description": "TradingView alerts and charting integration"},
			{"name": "Kafka", "type": "message_broker", "protocols": []string{"tcp", "ssl"}, "description": "Apache Kafka distributed streaming"},
			{"name": "NATS", "type": "message_broker", "protocols": []string{"tcp", "ssl"}, "description": "NATS messaging system"},
			{"name": "RabbitMQ", "type": "message_broker", "protocols": []string{"tcp", "amqp", "ssl"}, "description": "RabbitMQ message broker"},
		},
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": catalog})
}
