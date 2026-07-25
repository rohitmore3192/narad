package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type WSHub struct {
	clients    map[string]*WSClient
	register   chan *WSClient
	unregister chan *WSClient
	broadcast  chan WSMessage
	mu         sync.RWMutex
}

type WSClient struct {
	ID       string
	Conn     *websocket.Conn
	Channels []string
	Send     chan []byte
}

type WSMessage struct {
	Type      string `json:"type"`
	Channel   string `json:"channel,omitempty"`
	Data      any    `json:"data"`
	Timestamp string `json:"timestamp"`
}

func NewWSHub() *WSHub {
	h := &WSHub{
		clients:    make(map[string]*WSClient),
		register:   make(chan *WSClient),
		unregister: make(chan *WSClient),
		broadcast:  make(chan WSMessage, 256),
	}
	go h.run()
	return h
}

func (h *WSHub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.ID] = client
			h.mu.Unlock()
			log.Info().Str("client", client.ID).Msg("WebSocket client connected")

			// Send welcome
			msg, _ := json.Marshal(WSMessage{
				Type: "connected", Data: map[string]string{"session_id": client.ID},
				Timestamp: time.Now().Format(time.RFC3339),
			})
			client.Send <- msg

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
				close(client.Send)
			}
			h.mu.Unlock()
			log.Info().Str("client", client.ID).Msg("WebSocket client disconnected")

		case msg := <-h.broadcast:
			data, _ := json.Marshal(msg)
			h.mu.RLock()
			for _, client := range h.clients {
				if client.hasChannel(msg.Channel) {
					select {
					case client.Send <- data:
					default:
						go func(c *WSClient) { h.unregister <- c }(client)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (c *WSClient) hasChannel(channel string) bool {
	for _, ch := range c.Channels {
		if ch == channel || ch == "*" { return true }
	}
	return false
}

func (h *WSHub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Msg("websocket upgrade failed")
		return
	}

	client := &WSClient{
		ID:       fmt.Sprintf("ws-%s", uuid.New().String()[:8]),
		Conn:     conn,
		Channels: []string{"*"},
		Send:     make(chan []byte, 256),
	}

	h.register <- client

	defer func() {
		h.unregister <- client
		conn.Close()
	}()

	// Read pump
	go func() {
		defer func() { h.unregister <- client }()
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				break
			}

			var wsMsg struct {
				Type     string   `json:"type"`
				Channels []string `json:"channels,omitempty"`
			}
			if err := json.Unmarshal(msg, &wsMsg); err != nil {
				continue
			}

			switch wsMsg.Type {
			case "subscribe":
				if len(wsMsg.Channels) > 0 {
					client.Channels = wsMsg.Channels
				}
			case "ping":
				conn.WriteJSON(WSMessage{Type: "pong", Timestamp: time.Now().Format(time.RFC3339)})
			}
		}
	}()

	// Write pump
	for msg := range client.Send {
		if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			break
		}
	}
}

func (h *WSHub) Broadcast(channel string, data any) {
	h.broadcast <- WSMessage{
		Type:      "event",
		Channel:   channel,
		Data:      data,
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

func (h *WSHub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
