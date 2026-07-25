package server

import (
	"encoding/json"

	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog/log"
)

type EventPublisher struct {
	conn *nats.Conn
}

func NewEventPublisher(conn *nats.Conn) *EventPublisher {
	return &EventPublisher{conn: conn}
}

type PlatformEvent struct {
	Type      string      `json:"type"`
	Source    string      `json:"source"`
	Payload   interface{} `json:"payload"`
	Timestamp string      `json:"timestamp"`
}

func (ep *EventPublisher) Publish(eventType, source string, payload interface{}) {
	event := PlatformEvent{
		Type:    eventType,
		Source:  source,
		Payload: payload,
	}

	data, err := json.Marshal(event)
	if err != nil {
		log.Error().Err(err).Str("type", eventType).Msg("event marshal failed")
		return
	}

	subject := "narad.events." + eventType
	if err := ep.conn.Publish(subject, data); err != nil {
		log.Error().Err(err).Str("subject", subject).Msg("event publish failed")
		return
	}

	log.Debug().Str("type", eventType).Str("subject", subject).Msg("event published")
}

func (ep *EventPublisher) ServerCreated(serverID, serverName string) {
	ep.Publish("server.created", "server-registry", map[string]string{"id": serverID, "name": serverName})
}

func (ep *EventPublisher) ServerDeleted(serverID string) {
	ep.Publish("server.deleted", "server-registry", map[string]string{"id": serverID})
}

func (ep *EventPublisher) ConnectionCreated(connID, protocol string) {
	ep.Publish("connection.created", "connection-manager", map[string]string{"id": connID, "protocol": protocol})
}

func (ep *EventPublisher) AlertTriggered(alertID, severity, message string) {
	ep.Publish("alert.triggered", "alert-engine", map[string]string{"id": alertID, "severity": severity, "message": message})
}

func (ep *EventPublisher) ConfigChanged(key string) {
	ep.Publish("config.changed", "config-manager", map[string]string{"key": key})
}

func (ep *EventPublisher) TunnelStatusChanged(tunnelID, status string) {
	ep.Publish("tunnel.status", "tunnel-manager", map[string]string{"id": tunnelID, "status": status})
}
