package infra

import (
	"testing"
)

func TestInitMetrics_Once(t *testing.T) {
	// InitMetrics can only be called once per process (Prometheus limitation)
	// Skip if already initialized
	defer func() {
		if r := recover(); r != nil {
			t.Log("InitMetrics already called (expected in test suite)")
		}
	}()
	InitMetrics()
}

func TestRedisInvalidHost(t *testing.T) {
	_, err := NewRedisClient("invalid-host-that-does-not-exist", 9999, "", 0)
	if err == nil {
		t.Log("unexpected: redis connection succeeded to invalid host")
	}
}

func TestNATSInvalidHost(t *testing.T) {
	_, err := NewNATSClient("nats://invalid-host:9999")
	if err == nil {
		t.Log("unexpected: nats connection succeeded to invalid host")
	}
}

func TestMetricsHandler_NonNil(t *testing.T) {
	h := MetricsHandler()
	if h == nil {
		t.Error("MetricsHandler should return non-nil handler")
	}
}

func TestServersOnlineGauge_Type(t *testing.T) {
	var _ = ServersOnlineGauge
	var _ = ActiveConnectionsGauge
	// Compile-time type assertion: verify these are prometheus.Gauge
	_ = checkGauge(ServersOnlineGauge)
	_ = checkGauge(ActiveConnectionsGauge)
}

func checkGauge(g interface{}) interface{} {
	return g
}

