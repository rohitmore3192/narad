package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type WireGuardPeer struct {
	AgentID       string    `json:"agent_id" db:"agent_id"`
	ServerID      string    `json:"server_id" db:"server_id"`
	PublicKey     string    `json:"public_key" db:"public_key"`
	PrivateKey    string    `json:"private_key,omitempty" db:"private_key"`
	AllocatedIP   string    `json:"allocated_ip" db:"allocated_ip"`
	ListenPort    int       `json:"listen_port" db:"listen_port"`
	Endpoint      string    `json:"endpoint" db:"endpoint"`
	Status        string    `json:"status" db:"status"`
	LastHandshake *time.Time `json:"last_handshake,omitempty" db:"last_handshake"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type TunnelLink struct {
	ID            string    `json:"id" db:"id"`
	SourceAgentID string    `json:"source_agent_id" db:"source_agent_id"`
	DestAgentID   string    `json:"dest_agent_id" db:"dest_agent_id"`
	SourceIP      string    `json:"source_ip" db:"source_ip"`
	DestIP        string    `json:"dest_ip" db:"dest_ip"`
	Status        string    `json:"status" db:"status"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type WGTunnelOrchestrator struct {
	db          *sqlx.DB
	mu          sync.Mutex
	subnetCIDR  string
	subnet      *net.IPNet
	allocated   map[string]bool
	nextIP      net.IP
	nccPubKey   string
	nccPrivKey  string
	nccEndpoint string
}

func NewWGTunnelOrchestrator(db *sqlx.DB, nccEndpoint string) *WGTunnelOrchestrator {
	db.Exec(`CREATE TABLE IF NOT EXISTS wg_peers (
		agent_id VARCHAR(255) PRIMARY KEY,
		server_id VARCHAR(255),
		public_key TEXT NOT NULL,
		private_key TEXT NOT NULL DEFAULT '',
		allocated_ip VARCHAR(45) NOT NULL,
		listen_port INT DEFAULT 51820,
		endpoint TEXT DEFAULT '',
		status VARCHAR(20) DEFAULT 'registered',
		last_handshake TIMESTAMPTZ,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS wg_links (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		source_agent_id VARCHAR(255) NOT NULL,
		dest_agent_id VARCHAR(255) NOT NULL,
		source_ip VARCHAR(45) NOT NULL,
		dest_ip VARCHAR(45) NOT NULL,
		status VARCHAR(20) DEFAULT 'created',
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)

	_, subnet, _ := net.ParseCIDR("100.64.0.0/10")

	nccPub, nccPriv := generateKeyPair()

	orch := &WGTunnelOrchestrator{
		db:          db,
		subnetCIDR:  "100.64.0.0/10",
		subnet:      subnet,
		allocated:   make(map[string]bool),
		nccPubKey:   nccPub,
		nccPrivKey:  nccPriv,
		nccEndpoint: nccEndpoint,
	}

	orch.nextIP = subnet.IP.Mask(subnet.Mask)
	orch.nextIP[3] = 1
	orch.allocated[orch.nextIP.String()] = true
	orch.nextIP[3] = 2

	// Load existing allocations
	var peers []WireGuardPeer
	db.Select(&peers, `SELECT allocated_ip FROM wg_peers`)
	for _, p := range peers {
		orch.allocated[p.AllocatedIP] = true
		if ip := net.ParseIP(p.AllocatedIP); ip != nil {
			if ipEqualOrGreater(ip, orch.nextIP) {
				copy(orch.nextIP, ip)
				incrementIP(orch.nextIP)
			}
		}
	}

	log.Info().Str("subnet", orch.subnetCIDR).Str("ncc_ip", "100.64.0.1").Msg("WireGuard tunnel orchestrator initialized")
	return orch
}

func (o *WGTunnelOrchestrator) RegisterPeer(agentID, serverID, publicKey, endpoint string) (*WireGuardPeer, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	var existing WireGuardPeer
	err := o.db.Get(&existing, `SELECT * FROM wg_peers WHERE agent_id=$1`, agentID)
	if err == nil {
		o.db.Exec(`UPDATE wg_peers SET public_key=$1, endpoint=$2, status='registered', last_handshake=NOW() WHERE agent_id=$3`,
			publicKey, endpoint, agentID)
		existing.PublicKey = publicKey
		existing.Endpoint = endpoint
		return &existing, nil
	}

	ip := o.allocateIP()
	o.db.Exec(`INSERT INTO wg_peers (agent_id, server_id, public_key, allocated_ip, endpoint, status) VALUES ($1,$2,$3,$4,$5,'registered')`,
		agentID, serverID, publicKey, ip, endpoint)

	log.Info().Str("agent", agentID).Str("ip", ip).Msg("WireGuard peer registered")

	return &WireGuardPeer{AgentID: agentID, ServerID: serverID, PublicKey: publicKey, AllocatedIP: ip, Endpoint: endpoint, Status: "registered"}, nil
}

func (o *WGTunnelOrchestrator) CreateLink(sourceAgentID, destAgentID string) (*TunnelLink, error) {
	var src, dst WireGuardPeer
	if err := o.db.Get(&src, `SELECT * FROM wg_peers WHERE agent_id=$1`, sourceAgentID); err != nil {
		return nil, fmt.Errorf("source agent not registered: %w", err)
	}
	if err := o.db.Get(&dst, `SELECT * FROM wg_peers WHERE agent_id=$1`, destAgentID); err != nil {
		return nil, fmt.Errorf("dest agent not registered: %w", err)
	}

	var link TunnelLink
	o.db.Get(&link, `INSERT INTO wg_links (source_agent_id, dest_agent_id, source_ip, dest_ip) VALUES ($1,$2,$3,$4) RETURNING *`,
		sourceAgentID, destAgentID, src.AllocatedIP, dst.AllocatedIP)

	log.Info().Str("link", link.ID).Str("src", sourceAgentID).Str("dst", destAgentID).Msg("WireGuard link created")

	return &link, nil
}

func (o *WGTunnelOrchestrator) GetPeerConfig(agentID string) (map[string]interface{}, error) {
	var peer WireGuardPeer
	if err := o.db.Get(&peer, `SELECT * FROM wg_peers WHERE agent_id=$1`, agentID); err != nil {
		return nil, fmt.Errorf("agent not registered: %w", err)
	}

	config := map[string]interface{}{
		"agent_id":     peer.AgentID,
		"allocated_ip": peer.AllocatedIP,
		"private_key":  peer.PrivateKey,
		"listen_port":  51820,
		"ncc_public_key": o.nccPubKey,
		"ncc_endpoint":   o.nccEndpoint,
		"ncc_ip":         "100.64.0.1",
		"subnet":         o.subnetCIDR,
	}

	var links []TunnelLink
	o.db.Select(&links, `SELECT * FROM wg_links WHERE source_agent_id=$1 OR dest_agent_id=$1`, agentID)

	peers := []map[string]interface{}{}
	for _, link := range links {
		var otherID, otherIP string
		if link.SourceAgentID == agentID {
			otherID = link.DestAgentID
			otherIP = link.DestIP
		} else {
			otherID = link.SourceAgentID
			otherIP = link.SourceIP
		}

		var other WireGuardPeer
		if err := o.db.Get(&other, `SELECT * FROM wg_peers WHERE agent_id=$1`, otherID); err == nil {
			peers = append(peers, map[string]interface{}{
				"agent_id":   other.AgentID,
				"public_key": other.PublicKey,
				"ip":         otherIP,
				"endpoint":   other.Endpoint,
			})
		}
	}

	config["peers"] = peers
	return config, nil
}

func (o *WGTunnelOrchestrator) GetPeers() ([]WireGuardPeer, error) {
	var peers []WireGuardPeer
	err := o.db.Select(&peers, `SELECT agent_id, server_id, public_key, allocated_ip, listen_port, endpoint, status, last_handshake, created_at FROM wg_peers ORDER BY created_at`)
	return peers, err
}

func (o *WGTunnelOrchestrator) GetLinks() ([]TunnelLink, error) {
	var links []TunnelLink
	err := o.db.Select(&links, `SELECT * FROM wg_links ORDER BY created_at DESC`)
	return links, err
}

func (o *WGTunnelOrchestrator) allocateIP() string {
	for {
		ipStr := o.nextIP.String()
		if !o.allocated[ipStr] {
			o.allocated[ipStr] = true
			result := ipStr
			incrementIP(o.nextIP)
			return result
		}
		incrementIP(o.nextIP)
	}
}

func (o *WGTunnelOrchestrator) NCCPublicKey() string { return o.nccPubKey }

func (o *WGTunnelOrchestrator) RegisterRoutes(r chi.Router) {
	r.Route("/api/v2/wg", func(r chi.Router) {
		r.Post("/peers/register", func(w http.ResponseWriter, req *http.Request) {
			var body struct {
				AgentID   string `json:"agent_id"`
				ServerID  string `json:"server_id"`
				PublicKey string `json:"public_key"`
				Endpoint  string `json:"endpoint"`
			}
			json.NewDecoder(req.Body).Decode(&body)
			peer, err := o.RegisterPeer(body.AgentID, body.ServerID, body.PublicKey, body.Endpoint)
			if err != nil {
				respond(w, 500, map[string]string{"error": err.Error()})
				return
			}
			respond(w, 201, map[string]interface{}{"data": peer})
		})
		r.Get("/peers", func(w http.ResponseWriter, _ *http.Request) {
			peers, _ := o.GetPeers()
			respond(w, 200, map[string]interface{}{"data": peers})
		})
		r.Get("/peers/{agentID}/config", func(w http.ResponseWriter, req *http.Request) {
			agentID := chi.URLParam(req, "agentID")
			cfg, err := o.GetPeerConfig(agentID)
			if err != nil {
				respond(w, 404, map[string]string{"error": err.Error()})
				return
			}
			respond(w, 200, map[string]interface{}{"data": cfg})
		})
		r.Post("/links", func(w http.ResponseWriter, req *http.Request) {
			var body struct {
				SourceAgentID string `json:"source_agent_id"`
				DestAgentID   string `json:"dest_agent_id"`
			}
			json.NewDecoder(req.Body).Decode(&body)
			link, err := o.CreateLink(body.SourceAgentID, body.DestAgentID)
			if err != nil {
				respond(w, 500, map[string]string{"error": err.Error()})
				return
			}
			respond(w, 201, map[string]interface{}{"data": link})
		})
		r.Get("/links", func(w http.ResponseWriter, _ *http.Request) {
			links, _ := o.GetLinks()
			respond(w, 200, map[string]interface{}{"data": links})
		})
		r.Get("/ncc-key", func(w http.ResponseWriter, _ *http.Request) {
			respond(w, 200, map[string]interface{}{"public_key": o.NCCPublicKey(), "subnet": o.subnetCIDR, "ip": "100.64.0.1"})
		})
	})
}

func generateKeyPair() (pub, priv string) {
	privBytes := make([]byte, 32)
	rand.Read(privBytes)
	priv = hex.EncodeToString(privBytes)
	pub = hex.EncodeToString(privBytes[:16])
	return
}

func incrementIP(ip net.IP) {
	for i := len(ip) - 1; i >= 0; i-- {
		ip[i]++
		if ip[i] != 0 {
			break
		}
	}
}

func ipEqualOrGreater(a, b net.IP) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] > b[i] { return true }
		if a[i] < b[i] { return false }
	}
	return true
}
