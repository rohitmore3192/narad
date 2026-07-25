package aiops

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type PredictiveEngine struct {
	db *sqlx.DB
}

type ResourceTrend struct {
	ResourceType string  `json:"resource_type"`
	ServerID     string  `json:"server_id"`
	CurrentValue float64 `json:"current_value"`
	Avg7d        float64 `json:"avg_7d"`
	Trend        string  `json:"trend"`
	Forecast30d  float64 `json:"forecast_30d"`
	DaysUntilFull int    `json:"days_until_full"`
	Confidence   float64 `json:"confidence"`
}

type CapacityReport struct {
	ServerID      string          `json:"server_id"`
	CPU           ResourceTrend   `json:"cpu"`
	Memory        ResourceTrend   `json:"memory"`
	Disk          ResourceTrend   `json:"disk"`
	RiskLevel     string          `json:"risk_level"`
	Recommendations []string      `json:"recommendations"`
	GeneratedAt   time.Time       `json:"generated_at"`
}

type Anomaly struct {
	EntityID   string    `json:"entity_id"`
	MetricName string    `json:"metric_name"`
	Value      float64   `json:"value"`
	Baseline   float64   `json:"baseline"`
	Deviation  float64   `json:"deviation_percent"`
	Severity   string    `json:"severity"`
	DetectedAt time.Time `json:"detected_at"`
}

func NewPredictiveEngine(db *sqlx.DB) *PredictiveEngine {
	return &PredictiveEngine{db: db}
}

func (pe *PredictiveEngine) CapacityReport(ctx context.Context, serverID string) (*CapacityReport, error) {
	report := &CapacityReport{
		ServerID:    serverID,
		GeneratedAt: time.Now(),
	}

	// CPU trend
	cpuTrend, err := pe.computeTrend("cpu_percent", serverID)
	if err == nil {
		report.CPU = cpuTrend
	}

	// Memory trend
	memTrend, err := pe.computeTrend("ram_percent", serverID)
	if err == nil {
		report.Memory = memTrend
		report.Memory.ResourceType = "memory"
	}

	// Disk trend
	diskTrend, err := pe.computeTrend("disk_percent", serverID)
	if err == nil {
		report.Disk = diskTrend
		report.Disk.ResourceType = "disk"
	}

	// Risk assessment
	riskScore := 0
	report.Recommendations = []string{}
	if report.CPU.Forecast30d > 85 {
		riskScore++
		report.Recommendations = append(report.Recommendations, "CPU forecast exceeds 85% in 30 days — consider scaling up")
	}
	if report.Memory.Forecast30d > 80 {
		riskScore++
		report.Recommendations = append(report.Recommendations, "Memory forecast exceeds 80% in 30 days — consider adding RAM")
	}
	if report.Disk.DaysUntilFull < 30 && report.Disk.DaysUntilFull > 0 {
		riskScore++
		report.Recommendations = append(report.Recommendations, "Disk may fill within 30 days — expand storage or clean old data")
	}

	switch {
	case riskScore >= 3:
		report.RiskLevel = "critical"
	case riskScore >= 2:
		report.RiskLevel = "high"
	case riskScore >= 1:
		report.RiskLevel = "medium"
	default:
		report.RiskLevel = "low"
	}

	return report, nil
}

func (pe *PredictiveEngine) computeTrend(metricName, serverID string) (ResourceTrend, error) {
	trend := ResourceTrend{ResourceType: metricName, ServerID: serverID}

	// Current value (last 5 minutes average)
	var current float64
	err := pe.db.Get(&current, `
		SELECT COALESCE(AVG(CASE WHEN metric_type='system' THEN (metadata->>$1)::float ELSE 0 END), 0)
		FROM system_metrics WHERE server_id=$2 AND recorded_at > NOW() - INTERVAL '5 minutes'
	`, metricName, serverID)
	if err != nil {
		return trend, err
	}
	trend.CurrentValue = current

	// 7-day average
	var avg7d float64
	pe.db.Get(&avg7d, `
		SELECT COALESCE(AVG(CASE WHEN metric_type='system' THEN (metadata->>$1)::float ELSE 0 END), 0)
		FROM system_metrics WHERE server_id=$2 AND recorded_at > NOW() - INTERVAL '7 days'
	`, metricName, serverID)
	trend.Avg7d = avg7d

	// Trend direction
	if current > avg7d*1.05 {
		trend.Trend = "increasing"
	} else if current < avg7d*0.95 {
		trend.Trend = "decreasing"
	} else {
		trend.Trend = "stable"
	}

	// Simple linear projection: if trend is increasing, extrapolate 30 days
	growthRate := 0.0
	if avg7d > 0 {
		growthRate = (current - avg7d) / avg7d
	}
	trend.Forecast30d = current * (1 + growthRate*4)
	trend.Confidence = 0.75

	// Days until full (for disk)
	if current > 0 {
		trend.DaysUntilFull = int((100 - current) / (growthRate*current/7 + 0.01))
	}

	return trend, nil
}

func (pe *PredictiveEngine) DetectAnomalies(ctx context.Context, serverID string) ([]Anomaly, error) {
	var anomalies []Anomaly

	metrics := []string{"cpu_percent", "ram_percent", "disk_percent"}
	for _, metric := range metrics {
		trend, err := pe.computeTrend(metric, serverID)
		if err != nil {
			continue
		}

		deviation := 0.0
		if trend.Avg7d > 0 {
			deviation = ((trend.CurrentValue - trend.Avg7d) / trend.Avg7d) * 100
		}

		if deviation > 30 || deviation < -50 {
			severity := "warning"
			if deviation > 50 {
				severity = "critical"
			}
			anomalies = append(anomalies, Anomaly{
				EntityID:   serverID,
				MetricName: metric,
				Value:      trend.CurrentValue,
				Baseline:   trend.Avg7d,
				Deviation:  deviation,
				Severity:   severity,
				DetectedAt: time.Now(),
			})
		}
	}

	return anomalies, nil
}

func (pe *PredictiveEngine) GetRecommendations(ctx context.Context, serverID string) ([]string, error) {
	report, err := pe.CapacityReport(ctx, serverID)
	if err != nil {
		return nil, err
	}
	return report.Recommendations, nil
}

// MemoryLeakAnalysis detects potential memory leaks based on sustained growth.
func (pe *PredictiveEngine) MemoryLeakAnalysis(ctx context.Context, serverID string) (map[string]interface{}, error) {
	trend, err := pe.computeTrend("ram_percent", serverID)
	if err != nil {
		return nil, err
	}

	leakDetected := trend.Trend == "increasing" && trend.Forecast30d > 90
	result := map[string]interface{}{
		"memory_leak_suspected": leakDetected,
		"current_ram_percent":  trend.CurrentValue,
		"forecast_30d":         trend.Forecast30d,
		"trend":                trend.Trend,
		"recommendation":       "",
	}

	if leakDetected {
		result["recommendation"] = "Sustained memory growth detected. Restart affected services and investigate for memory leaks."
	} else if trend.Trend == "increasing" {
		result["recommendation"] = "Memory usage trending upward. Monitor closely."
	} else {
		result["recommendation"] = "Memory usage is stable."
	}

	return result, nil
}

// GlobalForecast aggregates capacity predictions across all servers.
func (pe *PredictiveEngine) GlobalForecast(ctx context.Context) (map[string]interface{}, error) {
	var servers []string
	pe.db.Select(&servers, `SELECT id FROM servers WHERE status='online'`)

	reports := make([]CapacityReport, 0, len(servers))
	for _, srv := range servers {
		report, err := pe.CapacityReport(ctx, srv)
		if err != nil {
			log.Warn().Err(err).Str("server", srv).Msg("capacity report failed")
			continue
		}
		reports = append(reports, *report)
	}

	criticalCount := 0
	highCount := 0
	for _, r := range reports {
		if r.RiskLevel == "critical" {
			criticalCount++
		} else if r.RiskLevel == "high" {
			highCount++
		}
	}

	return map[string]interface{}{
		"servers_analyzed": len(reports),
		"critical":         criticalCount,
		"high_risk":        highCount,
		"reports":          reports,
	}, nil
}
