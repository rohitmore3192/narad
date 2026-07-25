package tenancy

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

type Tenant struct {
	ID         string    `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	Plan       string    `json:"plan" db:"plan"`
	Status     string    `json:"status" db:"status"`
	MaxServers int       `json:"max_servers" db:"max_servers"`
	MaxUsers   int       `json:"max_users" db:"max_users"`
	MaxStorage int       `json:"max_storage_gb" db:"max_storage_gb"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type Usage struct {
	TenantID      string  `json:"tenant_id"`
	Servers       int     `json:"servers"`
	Users         int     `json:"users"`
	StorageGB     float64 `json:"storage_gb"`
	APICalls      int64   `json:"api_calls_24h"`
	DataTransferGB float64 `json:"data_transfer_gb_24h"`
}

type BillingInfo struct {
	Plan           string  `json:"plan"`
	MonthlyCost    float64 `json:"monthly_cost_usd"`
	NextBillingDate string  `json:"next_billing_date"`
	UsagePercent   float64 `json:"usage_percent"`
	Overages       float64 `json:"overages_usd"`
}

type Manager struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Manager {
	db.Exec(`CREATE TABLE IF NOT EXISTS tenants (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL UNIQUE,
		plan VARCHAR(20) DEFAULT 'free',
		status VARCHAR(20) DEFAULT 'active',
		max_servers INT DEFAULT 5,
		max_users INT DEFAULT 3,
		max_storage_gb INT DEFAULT 10,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS tenant_usage (
		id BIGSERIAL PRIMARY KEY,
		tenant_id UUID NOT NULL REFERENCES tenants(id),
		servers INT DEFAULT 0,
		users INT DEFAULT 0,
		storage_gb FLOAT DEFAULT 0,
		api_calls_24h BIGINT DEFAULT 0,
		data_transfer_gb_24h FLOAT DEFAULT 0,
		recorded_at TIMESTAMPTZ DEFAULT NOW()
	)`)

	return &Manager{db: db}
}

func (m *Manager) GetTenant(id string) (*Tenant, error) {
	var t Tenant
	err := m.db.Get(&t, `SELECT * FROM tenants WHERE id=$1`, id)
	return &t, err
}

func (m *Manager) ListTenants() ([]Tenant, error) {
	var tenants []Tenant
	err := m.db.Select(&tenants, `SELECT * FROM tenants ORDER BY created_at DESC`)
	return tenants, err
}

func (m *Manager) CreateTenant(name, plan string) (*Tenant, error) {
	limits := map[string]map[string]int{
		"free":       {"max_servers": 5, "max_users": 3, "max_storage_gb": 10},
		"pro":        {"max_servers": 50, "max_users": 20, "max_storage_gb": 100},
		"enterprise": {"max_servers": 1000, "max_users": 500, "max_storage_gb": 10000},
	}

	l := limits[plan]
	if l == nil {
		l = limits["free"]
	}

	var t Tenant
	err := m.db.Get(&t, `INSERT INTO tenants (name, plan, max_servers, max_users, max_storage_gb) VALUES ($1,$2,$3,$4,$5) RETURNING *`,
		name, plan, l["max_servers"], l["max_users"], l["max_storage_gb"])
	return &t, err
}

func (m *Manager) GetUsage(tenantID string) (*Usage, error) {
	u := &Usage{TenantID: tenantID}
	m.db.Get(&u.Servers, `SELECT COUNT(*) FROM servers`)
	m.db.Get(&u.Users, `SELECT COUNT(*) FROM users`)
	m.db.Get(&u.StorageGB, `SELECT COALESCE(SUM(storage_gb), 0) FROM servers`)

	// Record usage snapshot
	m.db.Exec(`INSERT INTO tenant_usage (tenant_id, servers, users, storage_gb) VALUES ($1,$2,$3,$4)`,
		tenantID, u.Servers, u.Users, u.StorageGB)

	return u, nil
}

func (m *Manager) GetBilling(tenantID string) (*BillingInfo, error) {
	t, err := m.GetTenant(tenantID)
	if err != nil {
		return nil, err
	}
	u, _ := m.GetUsage(tenantID)

	pricing := map[string]float64{"free": 0, "pro": 199, "enterprise": 999}
	cost := pricing[t.Plan]

	usagePct := 0.0
	if t.MaxServers > 0 {
		usagePct = float64(u.Servers) / float64(t.MaxServers) * 100
	}

	return &BillingInfo{
		Plan:           t.Plan,
		MonthlyCost:    cost,
		NextBillingDate: time.Now().AddDate(0, 1, 0).Format("2006-01-02"),
		UsagePercent:   usagePct,
	}, nil
}

func (m *Manager) CheckQuota(tenantID, resource string) (bool, string) {
	t, err := m.GetTenant(tenantID)
	if err != nil {
		return false, "tenant not found"
	}
	u, _ := m.GetUsage(tenantID)

	switch resource {
	case "servers":
		if u.Servers >= t.MaxServers {
			return false, fmt.Sprintf("Server limit reached (%d/%d)", u.Servers, t.MaxServers)
		}
	case "users":
		if u.Users >= t.MaxUsers {
			return false, fmt.Sprintf("User limit reached (%d/%d)", u.Users, t.MaxUsers)
		}
	}
	return true, ""
}


func (m *Manager) Routes() func(chi.Router) {
	mgr := m
	return func(r chi.Router) {
		r.Get("/tenants", func(w http.ResponseWriter, _ *http.Request) {
			tenants, _ := mgr.ListTenants()
			respond(w, 200, map[string]interface{}{"data": tenants})
		})
		r.Post("/tenants", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Name string `json:"name"`
				Plan string `json:"plan"`
			}
			json.NewDecoder(r.Body).Decode(&req)
			t, err := mgr.CreateTenant(req.Name, req.Plan)
			if err != nil {
				respond(w, 500, map[string]string{"error": err.Error()})
				return
			}
			respond(w, 201, map[string]interface{}{"data": t})
		})
		r.Get("/tenants/{id}/usage", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "id")
			u, _ := mgr.GetUsage(id)
			respond(w, 200, map[string]interface{}{"data": u})
		})
		r.Get("/tenants/{id}/billing", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "id")
			b, _ := mgr.GetBilling(id)
			respond(w, 200, map[string]interface{}{"data": b})
		})
		r.Get("/tenants/{id}/quota/{resource}", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "id")
			res := chi.URLParam(r, "resource")
			ok, msg := mgr.CheckQuota(id, res)
			respond(w, 200, map[string]interface{}{"allowed": ok, "message": msg})
		})
	}
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

