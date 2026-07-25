package marketplace

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type CatalogItem struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Version     string   `json:"version"`
	Icon        string   `json:"icon"`
	InstallCmd  string   `json:"install_cmd"`
	UninstallCmd string  `json:"uninstall_cmd"`
	Ports       []int    `json:"ports"`
	Tags        []string `json:"tags"`
	DocsURL     string   `json:"docs_url"`
}

type Marketplace struct {
	db       *sqlx.DB
	catalog  []CatalogItem
	submitJob func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error)
}

func New(db *sqlx.DB, submitJob func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error)) *Marketplace {
	db.Exec(`CREATE TABLE IF NOT EXISTS marketplace_installs (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		server_id VARCHAR(255) NOT NULL,
		item_id VARCHAR(100) NOT NULL,
		item_name VARCHAR(255) NOT NULL,
		status VARCHAR(20) DEFAULT 'installing',
		install_log TEXT,
		installed_at TIMESTAMPTZ DEFAULT NOW()
	)`)

	m := &Marketplace{
		db:        db,
		submitJob: submitJob,
		catalog: []CatalogItem{
			{ID: "redis", Name: "Redis", Description: "In-memory data structure store", Category: "database", Version: "7.4", Icon: "database", InstallCmd: "docker run -d --name redis -p 6379:6379 redis:7-alpine", UninstallCmd: "docker stop redis && docker rm redis", Ports: []int{6379}, Tags: []string{"cache", "database", "pubsub"}, DocsURL: "https://redis.io/docs"},
			{ID: "postgresql", Name: "PostgreSQL", Description: "Open source relational database", Category: "database", Version: "16", Icon: "database", InstallCmd: "docker run -d --name postgres -e POSTGRES_PASSWORD=narad -p 5432:5432 postgres:16-alpine", UninstallCmd: "docker stop postgres && docker rm postgres", Ports: []int{5432}, Tags: []string{"database", "sql", "relational"}, DocsURL: "https://www.postgresql.org/docs"},
			{ID: "prometheus", Name: "Prometheus", Description: "Monitoring system and time series database", Category: "monitoring", Version: "2.54", Icon: "activity", InstallCmd: "docker run -d --name prometheus -p 9090:9090 -v prometheus.yml:/etc/prometheus/prometheus.yml prom/prometheus:latest", UninstallCmd: "docker stop prometheus && docker rm prometheus", Ports: []int{9090}, Tags: []string{"monitoring", "metrics", "alerting"}, DocsURL: "https://prometheus.io/docs"},
			{ID: "grafana", Name: "Grafana", Description: "Observability and data visualization platform", Category: "monitoring", Version: "11.2", Icon: "bar-chart", InstallCmd: "docker run -d --name grafana -p 3000:3000 grafana/grafana:latest", UninstallCmd: "docker stop grafana && docker rm grafana", Ports: []int{3000}, Tags: []string{"monitoring", "dashboards", "visualization"}, DocsURL: "https://grafana.com/docs"},
			{ID: "node-exporter", Name: "Node Exporter", Description: "Prometheus exporter for hardware and OS metrics", Category: "monitoring", Version: "1.8", Icon: "server", InstallCmd: "docker run -d --name node-exporter -p 9100:9100 prom/node-exporter:latest", UninstallCmd: "docker stop node-exporter && docker rm node-exporter", Ports: []int{9100}, Tags: []string{"monitoring", "metrics", "prometheus"}, DocsURL: "https://github.com/prometheus/node_exporter"},
			{ID: "loki", Name: "Loki", Description: "Log aggregation system by Grafana", Category: "monitoring", Version: "3.1", Icon: "file-text", InstallCmd: "docker run -d --name loki -p 3100:3100 grafana/loki:latest", UninstallCmd: "docker stop loki && docker rm loki", Ports: []int{3100}, Tags: []string{"logging", "grafana", "observability"}, DocsURL: "https://grafana.com/docs/loki"},
			{ID: "tempo", Name: "Tempo", Description: "Distributed tracing backend by Grafana", Category: "monitoring", Version: "2.5", Icon: "git-branch", InstallCmd: "docker run -d --name tempo -p 3200:3200 grafana/tempo:latest", UninstallCmd: "docker stop tempo && docker rm tempo", Ports: []int{3200}, Tags: []string{"tracing", "grafana", "observability"}, DocsURL: "https://grafana.com/docs/tempo"},
			{ID: "jaeger", Name: "Jaeger", Description: "Distributed tracing system", Category: "monitoring", Version: "1.60", Icon: "search", InstallCmd: "docker run -d --name jaeger -p 16686:16686 -p 4317:4317 jaegertracing/all-in-one:latest", UninstallCmd: "docker stop jaeger && docker rm jaeger", Ports: []int{16686, 4317}, Tags: []string{"tracing", "opentelemetry", "observability"}, DocsURL: "https://www.jaegertracing.io/docs"},
			{ID: "portainer", Name: "Portainer", Description: "Container management UI", Category: "infrastructure", Version: "2.21", Icon: "box", InstallCmd: "docker run -d --name portainer -p 9443:9443 -v /var/run/docker.sock:/var/run/docker.sock portainer/portainer-ce:latest", UninstallCmd: "docker stop portainer && docker rm portainer", Ports: []int{9443}, Tags: []string{"docker", "containers", "management"}, DocsURL: "https://docs.portainer.io"},
			{ID: "uptime-kuma", Name: "Uptime Kuma", Description: "Self-hosted monitoring tool", Category: "monitoring", Version: "1.23", Icon: "check-circle", InstallCmd: "docker run -d --name uptime-kuma -p 3001:3001 louislam/uptime-kuma:latest", UninstallCmd: "docker stop uptime-kuma && docker rm uptime-kuma", Ports: []int{3001}, Tags: []string{"monitoring", "uptime", "status"}, DocsURL: "https://github.com/louislam/uptime-kuma"},
			{ID: "mysql", Name: "MySQL", Description: "Open source relational database", Category: "database", Version: "8.4", Icon: "database", InstallCmd: "docker run -d --name mysql -e MYSQL_ROOT_PASSWORD=narad -p 3306:3306 mysql:8.4", UninstallCmd: "docker stop mysql && docker rm mysql", Ports: []int{3306}, Tags: []string{"database", "sql", "relational"}, DocsURL: "https://dev.mysql.com/doc"},
			{ID: "mariadb", Name: "MariaDB", Description: "Community-developed MySQL fork", Category: "database", Version: "11.4", Icon: "database", InstallCmd: "docker run -d --name mariadb -e MYSQL_ROOT_PASSWORD=narad -p 3307:3306 mariadb:11", UninstallCmd: "docker stop mariadb && docker rm mariadb", Ports: []int{3307}, Tags: []string{"database", "sql", "mysql"}, DocsURL: "https://mariadb.com/kb"},
			{ID: "mongodb", Name: "MongoDB", Description: "NoSQL document database", Category: "database", Version: "7.0", Icon: "database", InstallCmd: "docker run -d --name mongodb -p 27017:27017 mongo:7", UninstallCmd: "docker stop mongodb && docker rm mongodb", Ports: []int{27017}, Tags: []string{"database", "nosql", "document"}, DocsURL: "https://www.mongodb.com/docs"},
			{ID: "nginx", Name: "NGINX", Description: "High-performance web server and reverse proxy", Category: "web", Version: "1.27", Icon: "globe", InstallCmd: "docker run -d --name nginx -p 80:80 -p 443:443 nginx:alpine", UninstallCmd: "docker stop nginx && docker rm nginx", Ports: []int{80, 443}, Tags: []string{"web", "proxy", "static"}, DocsURL: "https://nginx.org/en/docs"},
			{ID: "rabbitmq", Name: "RabbitMQ", Description: "Message broker", Category: "messaging", Version: "4.0", Icon: "message-circle", InstallCmd: "docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:4-management", UninstallCmd: "docker stop rabbitmq && docker rm rabbitmq", Ports: []int{5672, 15672}, Tags: []string{"messaging", "queue", "amqp"}, DocsURL: "https://www.rabbitmq.com/docs"},
			{ID: "kafka", Name: "Apache Kafka", Description: "Distributed event streaming platform", Category: "messaging", Version: "3.8", Icon: "zap", InstallCmd: "docker run -d --name kafka -p 9092:9092 apache/kafka:latest", UninstallCmd: "docker stop kafka && docker rm kafka", Ports: []int{9092}, Tags: []string{"messaging", "streaming", "events"}, DocsURL: "https://kafka.apache.org/documentation"},
			{ID: "elasticsearch", Name: "Elasticsearch", Description: "Distributed search and analytics engine", Category: "database", Version: "8.15", Icon: "search", InstallCmd: "docker run -d --name elasticsearch -p 9200:9200 -e discovery.type=single-node elasticsearch:8.15.0", UninstallCmd: "docker stop elasticsearch && docker rm elasticsearch", Ports: []int{9200}, Tags: []string{"search", "analytics", "fulltext"}, DocsURL: "https://www.elastic.co/guide"},
		},
	}

	log.Info().Int("catalog_items", len(m.catalog)).Msg("marketplace catalog loaded")
	return m
}

func (m *Marketplace) Catalog(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	search := r.URL.Query().Get("search")

	var items []CatalogItem
	for _, item := range m.catalog {
		if category != "" && item.Category != category {
			continue
		}
		if search != "" {
			found := false
			sl := strings.ToLower(search)
			for _, tag := range item.Tags {
				if strings.Contains(strings.ToLower(tag), sl) {
					found = true
					break
				}
			}
			if !found && !strings.Contains(strings.ToLower(item.Name), sl) && !strings.Contains(strings.ToLower(item.Description), sl) {
				continue
			}
		}
		items = append(items, item)
	}

	categories := []string{}
	seen := map[string]bool{}
	for _, item := range m.catalog {
		if !seen[item.Category] {
			categories = append(categories, item.Category)
			seen[item.Category] = true
		}
	}

	respond(w, 200, map[string]interface{}{
		"data":       items,
		"count":      len(items),
		"total":      len(m.catalog),
		"categories": categories,
	})
}

func (m *Marketplace) Install(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ItemID   string `json:"item_id"`
		ServerID string `json:"server_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, 400, map[string]string{"error": err.Error()})
		return
	}

	var item *CatalogItem
	for i := range m.catalog {
		if m.catalog[i].ID == req.ItemID {
			item = &m.catalog[i]
			break
		}
	}
	if item == nil {
		respond(w, 404, map[string]string{"error": "item not found in catalog"})
		return
	}

	jobID, err := m.submitJob("deploy", "marketplace_item", item.ID, req.ServerID, map[string]interface{}{
		"item_id":       item.ID,
		"item_name":     item.Name,
		"install_cmd":   item.InstallCmd,
		"uninstall_cmd": item.UninstallCmd,
		"server_id":     req.ServerID,
	})
	if err != nil {
		respond(w, 500, map[string]string{"error": fmt.Sprintf("failed to queue install: %v", err)})
		return
	}

	m.db.Exec(`INSERT INTO marketplace_installs (server_id, item_id, item_name, status) VALUES ($1,$2,$3,'installing')`,
		req.ServerID, item.ID, item.Name)

	log.Info().Str("item", item.Name).Str("server", req.ServerID).Str("job_id", jobID).Msg("marketplace install queued")
	respond(w, 202, map[string]interface{}{
		"message": fmt.Sprintf("%s installation queued", item.Name),
		"job_id":  jobID,
		"item":    item,
	})
}

func (m *Marketplace) InstalledItems(w http.ResponseWriter, r *http.Request) {
	serverID := r.URL.Query().Get("server_id")
	var items []map[string]interface{}
	query := `SELECT id, server_id, item_id, item_name, status, install_log, installed_at FROM marketplace_installs`
	args := []interface{}{}
	if serverID != "" {
		query += ` WHERE server_id = $1 ORDER BY installed_at DESC LIMIT 50`
		args = append(args, serverID)
	} else {
		query += ` ORDER BY installed_at DESC LIMIT 50`
	}
	rows, _ := m.db.Queryx(query, args...)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			row := map[string]interface{}{}
			rows.MapScan(row)
			items = append(items, row)
		}
	}
	respond(w, 200, map[string]interface{}{"data": items, "count": len(items)})
}

func (m *Marketplace) Routes() func(chi.Router) {
	return func(r chi.Router) {
		r.Get("/catalog", m.Catalog)
		r.Post("/install", m.Install)
		r.Get("/installed", m.InstalledItems)
	}
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
