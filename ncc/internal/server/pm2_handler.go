package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type Pm2Process struct {
	ID                int64                  `json:"id" db:"id"`
	ServerID          string                 `json:"server_id" db:"server_id"`
	Pm2InternalID     int                    `json:"pm2_internal_id" db:"pm2_internal_id"`
	Name              string                 `json:"name" db:"name"`
	Namespace         string                 `json:"namespace" db:"namespace"`
	Status            string                 `json:"status" db:"status"`
	PID               *int                   `json:"pid" db:"pid"`
	CPUPercent        float64                `json:"cpu_percent" db:"cpu_percent"`
	MemoryMB          float64                `json:"memory_mb" db:"memory_mb"`
	UptimeSeconds     int64                  `json:"uptime_seconds" db:"uptime_seconds"`
	Restarts          int                    `json:"restarts" db:"restarts"`
	UnstableRestarts  int                    `json:"unstable_restarts" db:"unstable_restarts"`
	ExecMode          string                 `json:"exec_mode" db:"exec_mode"`
	Instances         int                    `json:"instances" db:"instances"`
	NodeVersion       string                 `json:"node_version" db:"node_version"`
	ScriptPath        string                 `json:"script_path" db:"script_path"`
	ExecInterpreter   string                 `json:"exec_interpreter" db:"exec_interpreter"`
	WatchEnabled      bool                   `json:"watch_enabled" db:"watch_enabled"`
	EnvVars           json.RawMessage        `json:"env_vars" db:"env_vars"`
	LastSyncedAt      time.Time              `json:"last_synced_at" db:"last_synced_at"`
}

type Pm2LogEntry struct {
	ID              int64     `json:"id" db:"id"`
	ServerID        string    `json:"server_id" db:"server_id"`
	Pm2ProcessName  string    `json:"pm2_process_name" db:"pm2_process_name"`
	Stream          string    `json:"stream" db:"stream"`
	Message         string    `json:"message" db:"message"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

type Pm2Handler struct {
	db *sqlx.DB
}

func NewPm2Handler(db *sqlx.DB) *Pm2Handler {
	return &Pm2Handler{db: db}
}

func (h *Pm2Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v2/pm2", func(r chi.Router) {
		r.Get("/processes", h.ListProcesses)
		r.Get("/processes/{id}", h.GetProcess)
		r.Post("/processes/{id}/start", h.StartProcess)
		r.Post("/processes/{id}/stop", h.StopProcess)
		r.Post("/processes/{id}/restart", h.RestartProcess)
		r.Delete("/processes/{id}", h.DeleteProcess)
		r.Get("/processes/{id}/logs", h.GetLogs)
		r.Put("/processes/{id}/env", h.UpdateEnv)
		r.Post("/processes/{id}/scale", h.ScaleProcess)
		r.Get("/summary", h.Summary)
		r.Post("/sync", h.SyncFromAgent)
	})
}

func (h *Pm2Handler) ListProcesses(w http.ResponseWriter, r *http.Request) {
	serverID := r.URL.Query().Get("server_id")
	status := r.URL.Query().Get("status")
	search := r.URL.Query().Get("search")
	limit := parseIntDefault(r.URL.Query().Get("limit"), 100)
	offset := parseIntDefault(r.URL.Query().Get("offset"), 0)

	query := `SELECT * FROM pm2_processes WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if serverID != "" {
		query += ` AND server_id = $` + strconv.Itoa(argIdx)
		args = append(args, serverID)
		argIdx++
	}
	if status != "" {
		query += ` AND status = $` + strconv.Itoa(argIdx)
		args = append(args, status)
		argIdx++
	}
	if search != "" {
		query += ` AND name ILIKE '%' || $` + strconv.Itoa(argIdx) + ` || '%'`
		args = append(args, search)
		argIdx++
	}

	query += ` ORDER BY name ASC LIMIT $` + strconv.Itoa(argIdx) + ` OFFSET $` + strconv.Itoa(argIdx+1)
	args = append(args, limit, offset)

	var processes []Pm2Process
	err := h.db.Select(&processes, query, args...)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respond(w, 200, map[string]interface{}{"data": processes, "count": len(processes)})
}

func (h *Pm2Handler) GetProcess(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var p Pm2Process
	err := h.db.Get(&p, `SELECT * FROM pm2_processes WHERE id = $1`, id)
	if err != nil {
		respond(w, 404, map[string]string{"error": "PM2 process not found"})
		return
	}
	respond(w, 200, map[string]interface{}{"data": p})
}

func (h *Pm2Handler) StartProcess(w http.ResponseWriter, r *http.Request) {
	h.commandAgent(w, r, "start")
}

func (h *Pm2Handler) StopProcess(w http.ResponseWriter, r *http.Request) {
	h.commandAgent(w, r, "stop")
}

func (h *Pm2Handler) RestartProcess(w http.ResponseWriter, r *http.Request) {
	h.commandAgent(w, r, "restart")
}

func (h *Pm2Handler) DeleteProcess(w http.ResponseWriter, r *http.Request) {
	h.commandAgent(w, r, "delete")
}

func (h *Pm2Handler) commandAgent(w http.ResponseWriter, r *http.Request, action string) {
	id := chi.URLParam(r, "id")
	var p Pm2Process
	if err := h.db.Get(&p, `SELECT * FROM pm2_processes WHERE id = $1`, id); err != nil {
		respond(w, 404, map[string]string{"error": "PM2 process not found"})
		return
	}

	cmdType := "pm2_" + action + ":" + p.Name
	h.db.Exec(`INSERT INTO agent_commands (agent_id, command_type, params) 
		SELECT id, $1, '{}' FROM agents WHERE server_id = $2 LIMIT 1`,
		cmdType, p.ServerID)

	log.Info().Str("process", p.Name).Str("action", action).Str("server_id", p.ServerID).Msg("PM2 command queued for agent")

	respond(w, 200, map[string]interface{}{
		"message": "PM2 " + action + " command queued for " + p.Name,
		"process": p.Name,
		"action":  action,
	})
}

func (h *Pm2Handler) ScaleProcess(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Instances int `json:"instances"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.Instances < 1 {
		respond(w, 400, map[string]string{"error": "instances must be >= 1"})
		return
	}

	var p Pm2Process
	if err := h.db.Get(&p, `SELECT * FROM pm2_processes WHERE id = $1`, id); err != nil {
		respond(w, 404, map[string]string{"error": "PM2 process not found"})
		return
	}

	cmdType := "pm2_scale:" + p.Name + ":" + strconv.Itoa(req.Instances)
	h.db.Exec(`INSERT INTO agent_commands (agent_id, command_type, params) 
		SELECT id, $1, '{"instances":$2}' FROM agents WHERE server_id = $3 LIMIT 1`,
		cmdType, req.Instances, p.ServerID)

	respond(w, 200, map[string]interface{}{
		"message":   "PM2 scale command queued",
		"process":   p.Name,
		"instances": req.Instances,
	})
}

func (h *Pm2Handler) GetLogs(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var p Pm2Process
	if err := h.db.Get(&p, `SELECT * FROM pm2_processes WHERE id = $1`, id); err != nil {
		respond(w, 404, map[string]string{"error": "PM2 process not found"})
		return
	}

	limit := parseIntDefault(r.URL.Query().Get("limit"), 100)
	var logs []Pm2LogEntry
	err := h.db.Select(&logs,
		`SELECT * FROM pm2_logs WHERE server_id = $1 AND pm2_process_name = $2 ORDER BY created_at DESC LIMIT $3`,
		p.ServerID, p.Name, limit)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respond(w, 200, map[string]interface{}{"data": logs, "process": p.Name})
}

func (h *Pm2Handler) UpdateEnv(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Env json.RawMessage `json:"env"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	_, err := h.db.Exec(`UPDATE pm2_processes SET env_vars = $1 WHERE id = $2`, req.Env, id)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]string{"message": "environment variables updated"})
}

func (h *Pm2Handler) Summary(w http.ResponseWriter, r *http.Request) {
	var result []struct {
		Status string `db:"status"`
		Count  int    `db:"count"`
	}
	h.db.Select(&result, `SELECT status, COUNT(*) as count FROM pm2_processes GROUP BY status`)

	var total int
	h.db.Get(&total, `SELECT COUNT(*) FROM pm2_processes`)

	summary := map[string]int{"total": total}
	for _, r := range result {
		summary[r.Status] = r.Count
	}

	respond(w, 200, map[string]interface{}{"data": summary})
}

func (h *Pm2Handler) SyncFromAgent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServerID  string        `json:"server_id"`
		Processes []Pm2Process  `json:"processes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, 400, map[string]string{"error": "invalid body: " + err.Error()})
		return
	}

	inserted := 0
	updated := 0

	for _, p := range req.Processes {
		p.ServerID = req.ServerID
		result, err := h.db.Exec(`
			INSERT INTO pm2_processes (server_id, pm2_internal_id, name, namespace, status, pid, cpu_percent, memory_mb, uptime_seconds, restarts, unstable_restarts, exec_mode, instances, node_version, script_path, exec_interpreter, watch_enabled, env_vars, last_synced_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,NOW())
			ON CONFLICT (server_id, pm2_internal_id) DO UPDATE SET
				status=$5, pid=$6, cpu_percent=$7, memory_mb=$8, uptime_seconds=$9, restarts=$10, unstable_restarts=$11, exec_mode=$12, instances=$13, node_version=$14, script_path=$15, exec_interpreter=$16, watch_enabled=$17, env_vars=$18, last_synced_at=NOW()
		`, p.ServerID, p.Pm2InternalID, p.Name, p.Namespace, p.Status, p.PID, p.CPUPercent, p.MemoryMB, p.UptimeSeconds, p.Restarts, p.UnstableRestarts, p.ExecMode, p.Instances, p.NodeVersion, p.ScriptPath, p.ExecInterpreter, p.WatchEnabled, p.EnvVars)

		if err == nil {
			rows, _ := result.RowsAffected()
			if rows == 1 {
				inserted++
			} else {
				updated++
			}
		}
	}

	log.Info().Str("server_id", req.ServerID).Int("inserted", inserted).Int("updated", updated).Msg("PM2 sync from agent")

	respond(w, 200, map[string]interface{}{
		"message":   "PM2 sync complete",
		"inserted": inserted,
		"updated":  updated,
	})
}

func parseIntDefault(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}
