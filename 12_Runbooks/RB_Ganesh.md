# Narad Runbook — Ganesh Analytics Engine

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / Data Engineering / Quant Team

## Overview

Ganesh is the P0 Analytics Engine responsible for real-time market data computation, technical indicators, strategy analytics, and historical data aggregation. This runbook covers operational procedures for calculation pipeline health, cache management, and performance tuning.

| Property | Value |
|----------|-------|
| Criticality | P0 |
| Language | Python / Go |
| Port | 9090 (gRPC) |
| Health | `/health` endpoint |
| Logs | `/var/log/algoiq/ganesh/` |
| Cache | Redis (hit rate > 95% required) |
| Compute | Real-time + batch analytics |

## Health Checks

### Quick Health Check

```bash
# gRPC health probe
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/Health

# REST health endpoint
curl -s http://localhost:9090/health | jq .

# Process check
systemctl status ganesh-analytics

# Cache health
redis-cli -h localhost -p 6379 PING
redis-cli -h localhost -p 6379 INFO stats | grep -E "keyspace_hits|keyspace_misses"
```

### Deep Health Diagnostics

```bash
# Active calculation pipelines
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/ListPipelines | jq .

# Calculation throughput (computations/sec)
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetThroughput | jq .

# Pipeline latency breakdown
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetPipelineLatency | jq .

# Cache hit rate
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetCacheStats | jq .

# Data dependency graph status
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetDependencyStatus | jq .
```

### Health Check Script

```bash
#!/bin/bash
# ganesh-health-check.sh

GANESH_PORT=9090
ALERT_EMAIL="data-eng@company.com"
REPORT="/tmp/ganesh-health-$(date +%Y%m%d-%H%M).txt"

echo "=== Ganesh Health Check: $(date) ===" | tee "$REPORT"

# 1. Process
echo -n "Process: " | tee -a "$REPORT"
if systemctl is-active --quiet ganesh-analytics; then
    echo "RUNNING" | tee -a "$REPORT"
else
    echo "DOWN — CRITICAL" | tee -a "$REPORT"
    exit 1
fi

# 2. gRPC endpoint
echo -n "gRPC: " | tee -a "$REPORT"
if grpcurl -plaintext localhost:$GANESH_PORT list 2>/dev/null | grep -q "GaneshService"; then
    echo "RESPONDING" | tee -a "$REPORT"
else
    echo "UNREACHABLE" | tee -a "$REPORT"
fi

# 3. Cache hit rate
HIT_RATE=$(redis-cli -h localhost INFO stats 2>/dev/null | \
  awk -F: '/keyspace_hits/ {hits=$2} /keyspace_misses/ {misses=$2} END {
    total = hits + misses
    if (total > 0) printf "%.1f", (hits / total) * 100
    else print "0"
  }')
echo "Cache hit rate: ${HIT_RATE}%" | tee -a "$REPORT"
if [ "$(echo "$HIT_RATE < 95" | bc -l 2>/dev/null || echo 0)" -eq 1 ]; then
    echo "WARNING: Cache hit rate below 95%" | tee -a "$REPORT"
fi

# 4. Pipeline status
echo "Pipeline Status:" | tee -a "$REPORT"
grpcurl -plaintext localhost:$GANESH_PORT ganesh.v1.GaneshService/ListPipelines 2>/dev/null | \
  jq -r '.pipelines[] | "\(.name): \(.status) (latency: \(.p99_ms)ms)"' | tee -a "$REPORT"

# 5. Failed calculations
FAILED=$(grpcurl -plaintext localhost:$GANESH_PORT ganesh.v1.GaneshService/GetFailedCalculations 2>/dev/null | jq -r '.count')
echo "Failed calculations (last 5 min): $FAILED" | tee -a "$REPORT"
if [ "$FAILED" -gt 10 ]; then
    echo "WARNING: $FAILED failed calculations" | tee -a "$REPORT"
fi
```

## Restart Procedures

### Graceful Restart

```bash
# 1. Check active calculations
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetActiveCalculations | jq .

# 2. Pause new calculation submissions
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/PauseCalculations

# 3. Wait for running calculations to drain (timeout: 60s)
for i in $(seq 1 60); do
  ACTIVE=$(grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetActiveCalculations | jq '.count')
  if [ "$ACTIVE" -eq 0 ]; then break; fi
  sleep 1
done

# 4. Stop Ganesh
systemctl stop ganesh-analytics

# 5. Verify Redis cache is intact
redis-cli -h localhost DBSIZE

# 6. Start Ganesh
systemctl start ganesh-analytics

# 7. Verify pipelines resume
sleep 10
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/ResumeCalculations

# 8. Verify data consistency
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/VerifyDataIntegrity | jq .
```

### Hard Restart (Cache Loss Expected)

```bash
systemctl stop ganesh-analytics
redis-cli -h localhost FLUSHALL   # Only if cache corruption suspected
systemctl start ganesh-analytics
sleep 10

# Trigger cache warming
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/WarmCache | jq .

# Verify cache population
redis-cli -h localhost DBSIZE
```

## Cache Warming

### When Cache Warming is Required

- After Ganesh restart (cache is empty)
- After Redis restart or failover
- After data source migration
- After market data gap/replay
- Cache hit rate drops below 80%

### Manual Cache Warming

```bash
# Warm specific symbol universe
grpcurl -plaintext -d '{"universe": ["NIFTY", "BANKNIFTY", "SENSEX"], "lookback_days": 30}' \
  localhost:9090 ganesh.v1.GaneshService/WarmCache

# Warm technical indicators
grpcurl -plaintext -d '{
  "indicators": ["SMA", "EMA", "RSI", "MACD", "BB", "ATR"],
  "symbols": ["NIFTY25JULFUT", "BANKNIFTY25JULFUT"],
  "timeframes": ["1m", "5m", "15m", "1h", "1d"]
}' localhost:9090 ganesh.v1.GaneshService/WarmIndicators

# Warm options chain analytics
grpcurl -plaintext -d '{"underlying": "NIFTY", "expiry": "2026-07-23"}' \
  localhost:9090 ganesh.v1.GaneshService/WarmOptionsChain

# Check warming progress
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetWarmupProgress | jq .
```

### Automated Cache Warming

```bash
# Cron job for pre-market cache warming (8:45 AM IST)
# /etc/cron.d/ganesh-cache-warm
45 8 * * 1-5 root /opt/algoiq/scripts/ganesh-warm-cache.sh

#!/bin/bash
# ganesh-warm-cache.sh

echo "Starting pre-market cache warming: $(date)"

# Warm market data cache
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/WarmCache

# Warm all active strategies' indicators
STRATEGIES=$(grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/ListActiveStrategies | jq -r '.strategies[].id')

for strat_id in $STRATEGIES; do
  echo "Warming strategy: $strat_id"
  grpcurl -plaintext -d "{\"strategy_id\": \"$strat_id\"}" \
    localhost:9090 ganesh.v1.GaneshService/WarmStrategyCache
done

echo "Cache warming complete: $(date)"
echo "Cache size: $(redis-cli -h localhost DBSIZE) keys"
```

## Calculation Failures

### Failure Diagnosis

```bash
# Recent failures with details
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetFailedCalculations | jq .

# Failure categories
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetFailureBreakdown | jq .

# Specific calculation debug
grpcurl -plaintext -d '{"calc_id": "CALC-12345"}' \
  localhost:9090 ganesh.v1.GaneshService/GetCalculationDebug | jq .

# Pipeline error logs
journalctl -u ganesh-analytics -n 200 | grep -E "ERROR|FAILED|PANIC"
```

### Common Failure Scenarios

#### Scenario 1: Division by Zero / NaN in Calculation

```bash
# Check input data quality
grpcurl -plaintext -d '{"symbol": "SYMBOL-X", "timeframe": "1m", "lookback": 100}' \
  localhost:9090 ganesh.v1.GaneshService/GetRawData | jq '.data[] | select(.close == 0)'

# Resolution:
# 1. Identify null/zero data points
# 2. Replay market data for affected period
# 3. Re-trigger calculation
grpcurl -plaintext -d '{"calc_id": "CALC-12345", "action": "RETRY"}' \
  localhost:9090 ganesh.v1.GaneshService/ManageCalculation
```

#### Scenario 2: Calculation Timeout

```bash
# Check timeout threshold
cat /etc/algoiq/ganesh/config.yaml | grep calc_timeout

# Increase timeout for complex calculations (if appropriate)
# Edit /etc/algoiq/ganesh/config.yaml
# calc_timeout_ms: 10000  # increase from 5000

# Check if downstream data dependency is slow
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetDependencyLatency | jq .
```

#### Scenario 3: Memory Exhaustion During Calculation

```bash
# Check memory usage
ps aux | grep ganesh-analytics
journalctl -u ganesh-analytics | grep -i "OOM\|out of memory"

# Resolution:
# 1. Reduce concurrent calculations
# 2. Increase per-calculation memory limit
# 3. Restart Ganesh with larger heap
#    Edit /etc/algoiq/ganesh/config.yaml
#    max_concurrent_calcs: 16  # reduce from 32
#    memory_limit_mb: 4096     # increase from 2048
systemctl restart ganesh-analytics
```

## Data Dependency Issues

### Dependency Graph

```
Market Data Feed (Lakshmi)
    ├── Tick Data
    ├── OHLCV Bars
    └── Order Book Depth
            │
            ▼
    Ganesh Analytics
    ├── Technical Indicators ──► Strategy Engine
    ├── Options Greeks       ──► Risk Engine (Vega)
    ├── Volume Profile       ──► Execution Engine (Surya)
    └── Market Regime        ──► AI Engine (Manthan)
```

### Diagnosing Dependency Failures

```bash
# Check upstream data health
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetDependencyStatus | jq .

# Check Lakshmi data feed
grpcurl -plaintext localhost:9091 lakshmi.v1.LakshmiService/GetFeedStatus | jq .

# Check data freshness (how stale is the data?)
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetDataFreshness | jq .

# Identify which symbols have stale data
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetStaleSymbols | jq .
```

### Resolution for Dependency Issues

```bash
# 1. If Lakshmi feed is delayed or down
#    Refer to Lakshmi Data Engine runbook
#    Verify Lakshmi health: grpcurl -plaintext localhost:9091 lakshmi.v1.LakshmiService/Health

# 2. If specific symbols have gaps
grpcurl -plaintext -d '{
  "symbols": ["NIFTY25JULFUT"],
  "start_time": "2026-07-19T09:00:00Z",
  "end_time": "2026-07-19T10:00:00Z"
}' localhost:9090 ganesh.v1.GaneshService/RequestDataBackfill

# 3. Full market data replay (major gap)
grpcurl -plaintext -d '{
  "symbols": ["*"],
  "start_time": "2026-07-19T09:00:00Z",
  "source": "exchange_backup"
}' localhost:9090 ganesh.v1.GaneshService/TriggerFullReplay
```

## Performance Tuning

### Key Performance Metrics

| Metric | Target | Warning | Critical |
|--------|--------|---------|----------|
| Cache hit rate | > 95% | < 95% | < 80% |
| Calculation p95 latency | < 10ms | > 50ms | > 200ms |
| Pipeline throughput | > 10K calc/s | < 5K calc/s | < 1K calc/s |
| Data freshness | < 100ms | < 1s | > 5s |
| Error rate | < 0.1% | > 0.5% | > 2% |
| Memory usage | < 70% | > 80% | > 90% |

### Tuning Procedures

#### Cache Configuration

```yaml
# /etc/algoiq/ganesh/config.yaml
cache:
  redis_host: localhost
  redis_port: 6379
  default_ttl: 3600        # 1 hour for indicator values
  ohlcv_ttl: 86400         # 24 hours for OHLCV data
  options_chain_ttl: 300   # 5 min for options chain
  max_memory_policy: allkeys-lru
  max_memory: 8gb
```

#### Worker Pool Tuning

```yaml
# /etc/algoiq/ganesh/config.yaml
workers:
  calculation_workers: 16    # CPU-bound: num_cpu * 2
  io_workers: 8              # I/O-bound (market data fetch)
  warmup_workers: 4          # Cache warming (batch)
  preempt_workers: 2         # High-priority calculations

# Adjust based on:
# - CPU cores available
# - Calculation complexity (heavy math = more workers)
# - I/O wait time (high I/O = more io_workers)
```

#### Symbol Prioritization

```yaml
# /etc/algoiq/ganesh/config.yaml
priority:
  high: ["NIFTY", "BANKNIFTY", "SENSEX"]       # Major indices
  medium: ["RELIANCE", "HDFCBANK", "INFY"]       # High-weight components
  low: ["*"]                                      # All others
  max_concurrent_high: 4
  max_concurrent_medium: 8
  max_concurrent_low: 16
```

#### Garbage Collection Tuning (Go)

```bash
# Check current GC stats
curl -s http://localhost:9090/debug/vars | jq '.memstats'

# Tune via environment variable
# GOGC=200 (default 100, higher = less frequent GC, more memory)
# Set in /etc/systemd/system/ganesh-analytics.service
# Environment="GOGC=200"
# Environment="GOMEMLIMIT=4GiB"

systemctl daemon-reload
systemctl restart ganesh-analytics
```

## Common Issues

### Issue 1: Cache Stampede on Restart

**Symptoms:** After restart, all calculations hit cache misses simultaneously, causing CPU spike.

```bash
# Mitigation:
# 1. Enable cache stampede protection
#    /etc/algoiq/ganesh/config.yaml
#    cache:
#      stampede_protection: true
#      stampede_lock_ttl_ms: 5000

# 2. Gradual warming instead of all-at-once
grpcurl -plaintext -d '{"mode": "GRADUAL", "batch_size": 50, "batch_delay_ms": 100}' \
  localhost:9090 ganesh.v1.GaneshService/WarmCache
```

### Issue 2: Stale Indicator Values

**Symptoms:** Indicators not updating with latest market data.

```bash
# Check data freshness
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetDataFreshness | jq .

# Force re-evaluation for specific symbols
grpcurl -plaintext -d '{"symbols": ["NIFTY25JULFUT"], "force": true}' \
  localhost:9090 ganesh.v1.GaneshService/Recalculate

# Check for upstream data gap
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetDataGaps | jq .
```

### Issue 3: High Memory Usage

**Symptoms:** Ganesh consuming > 80% allocated memory.

```bash
# Check memory breakdown
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetMemoryProfile | jq .

# Reduce in-memory cache
# /etc/algoiq/ganesh/config.yaml
# in_memory_cache_max_items: 50000  # reduce from 100000

# Increase Redis dependency (offload to Redis)
# /etc/algoiq/ganesh/config.yaml
# in_memory_cache_enabled: false

systemctl restart ganesh-analytics
```

## Escalation Path

| Condition | Severity | Action |
|-----------|----------|--------|
| Ganesh process down | Sev 1 | Page data engineering; all analytics unavailable |
| Cache hit rate < 80% | Sev 2 | Warm cache urgently; investigate Redis |
| Calculation error rate > 2% | Sev 2 | Investigate calculations; check upstream data |
| Data freshness > 5 seconds | Sev 2 | Check upstream data feeds (Lakshmi) |
| Cache hit rate < 95% | Sev 3 | Schedule cache review within 4 hours |
| Latency > 100ms (p95) | Sev 3 | Performance tuning during next window |

## Related Documentation

- [RB_Engines.md](RB_Engines.md) — General Engine Operations
- [RB_Surya.md](RB_Surya.md) — Surya Execution Engine
- [RB_Vega.md](RB_Vega.md) — Vega Risk Engine
- [Troubleshooting.md](Troubleshooting.md) — General Troubleshooting
