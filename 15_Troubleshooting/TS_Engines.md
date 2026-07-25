# Narad Troubleshooting — AlgoIQ Engines

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / Support

## Overview

This guide covers troubleshooting for the 10 AlgoIQ engines. Focus is on startup failures, gRPC connectivity, port conflicts, resource exhaustion, and common log patterns.

## Engine Reference Table

| Engine | Port | Process | Criticality |
|--------|------|---------|-------------|
| Ganesh (Analytics) | 9090 | ganesh-analytics | P0 |
| Lakshmi (Data) | 9091 | lakshmi-data | P0 |
| Surya (Execution) | 9092 | surya-execution | P0 |
| Vega (Risk) | 9093 | vega-risk | P0 |
| Kavach (Security) | 9094 | kavach-security | P0 |
| Suchak (Notification) | 9095 | suchak-notify | P1 |
| Rakshak (Guard) | 9096 | rakshak-guard | P0 |
| Garuda (Gateway) | 9097 | garuda-gateway | P0 |
| Chitragupta (Audit) | 9098 | chitragupta-audit | P1 |
| Manthan (AI) | 9099 | manthan-ai | P1 |

## Issue 1: Engine Startup Failures

**Symptoms:**
- `systemctl start <engine>` fails
- Engine process starts then immediately exits
- Log: `"Fatal error during initialization"` or `"Failed to start"`

**Common Causes and Diagnosis:**

### Config File Errors

```bash
# Validate engine configuration
cat /etc/algoiq/<engine>/config.yaml | python3 -c "import yaml; yaml.safe_load(open('/dev/stdin'))"
# Or: yamllint /etc/algoiq/<engine>/config.yaml

# Check for missing required fields
cat /etc/algoiq/<engine>/config.yaml | grep -E "^(port|host|db_url|redis_url)"
```

### Port Already in Use

```bash
# Check if port is occupied
ss -tlnp | grep <port>
netstat -ano | findstr <port>  # Windows

# Example: Port 9092 already used
fuser 9092/tcp  # Linux — shows PID
kill -9 <PID>  # Kill the occupying process
# Or reconfigure engine to use different port
```

### Missing Dependencies

```bash
# Check for required services
systemctl status postgresql redis-server nats-server

# Check database migration status
go run cmd/migrate/main.go status

# Check if required directories exist
ls -la /var/log/algoiq/<engine>/
ls -la /var/lib/algoiq/<engine>/
```

### TLS / Certificate Issues

```bash
# Check certificate validity
openssl x509 -in /etc/algoiq/certs/<engine>-cert.pem -noout -dates -subject

# Check if certificate has correct permissions
ls -la /etc/algoiq/certs/
# Expected: 600 for private keys, 644 for certificates

# Regenerate certificates if expired
/opt/algoiq/scripts/renew-certificates.sh
```

**General Startup Diagnostic:**

```bash
# Full startup diagnostic for an engine
ENGINE=surya
PORT=9092

echo "=== Startup Diagnostic: $ENGINE ==="

# 1. Process
echo -n "Process: "
systemctl is-active --quiet $ENGINE-execution && echo "RUNNING" || echo "STOPPED"

# 2. Port
echo -n "Port $PORT: "
ss -tlnp | grep -q ":$PORT " && echo "IN USE" || echo "FREE"

# 3. Config
echo -n "Config: "
if [ -f /etc/algoiq/$ENGINE/config.yaml ]; then
    python3 -c "import yaml; yaml.safe_load(open('/etc/algoiq/$ENGINE/config.yaml'))" 2>/dev/null && echo "VALID" || echo "INVALID"
else
    echo "MISSING"
fi

# 4. Dependencies
systemctl is-active --quiet postgresql && echo "PostgreSQL: RUNNING" || echo "PostgreSQL: STOPPED"
systemctl is-active --quiet redis-server && echo "Redis: RUNNING" || echo "Redis: STOPPED"

# 5. Logs (last 20 lines)
echo "Recent logs:"
journalctl -u $ENGINE-execution -n 20 --no-pager
```

## Issue 2: gRPC Connectivity

**Symptoms:**
- `grpcurl` fails with `connection refused` or `unavailable`
- Engine-to-engine communication failing
- Log: `"gRPC dial failed: context deadline exceeded"`

### Diagnosis

```bash
# Check if gRPC port is listening
ss -tlnp | grep <port>
grpcurl -plaintext localhost:<port> list

# Check gRPC health
grpcurl -plaintext localhost:<port> grpc.health.v1.Health/Check

# Check firewall rules
iptables -L -n | grep <port>
ufw status

# Check if TLS is required but not configured
# Engine logs: "tls: first record does not look like a TLS handshake"
# If plaintext is expected: ensure `insecure: true` in client config
```

### Resolution

```bash
# 1. Restart the engine
systemctl restart <engine>-execution

# 2. If TLS mismatch:
# Client using TLS but server expecting plaintext:
# Update client config: insecure: true
# Or add TLS certs to client

# 3. If firewall blocking:
ufw allow <port>/tcp
firewall-cmd --add-port=<port>/tcp --permanent
firewall-cmd --reload

# 4. Test with grpcurl
grpcurl -plaintext localhost:<port> list
# Expected: list of available services
```

### Cross-Engine gRPC Health Check

```bash
#!/bin/bash
# cross-engine-grpc-check.sh

ENGINES=(
    "9090:ganesh"
    "9091:lakshmi"
    "9092:surya"
    "9093:vega"
    "9094:kavach"
    "9095:suchak"
    "9096:rakshak"
    "9097:garuda"
    "9098:chitragupta"
    "9099:manthan"
)

echo "=== Cross-Engine gRPC Health ==="
for entry in "${ENGINES[@]}"; do
    PORT="${entry%%:*}"
    NAME="${entry##*:}"
    echo -n "$NAME ($PORT): "
    if grpcurl -plaintext -max-time 2 localhost:$PORT list > /dev/null 2>&1; then
        SERVICES=$(grpcurl -plaintext -max-time 2 localhost:$PORT list 2>/dev/null | wc -l)
        echo "OK ($SERVICES services)"
    else
        echo "UNREACHABLE"
    fi
done
```

## Issue 3: Port Conflicts

**Symptoms:**
- Engine fails to start: `"bind: address already in use"`
- Two engines trying to use the same port
- After restart, engine uses unexpected port

### Diagnosis

```bash
# Find all listening ports on the system
ss -tlnp | sort -t: -k2 -n

# Check what's using a specific port
ss -tlnp | grep :9090

# Check all AlgoIQ ports (9090-9099)
for port in $(seq 9090 9099); do
    PID=$(ss -tlnp | grep ":$port " | awk '{print $NF}' | grep -oP 'pid=\K\d+')
    if [ -n "$PID" ]; then
        PROC=$(ps -p $PID -o comm= 2>/dev/null)
        echo "Port $port: PID=$PID Process=$PROC"
    else
        echo "Port $port: FREE"
    fi
done
```

### Resolution

```bash
# 1. If wrong process occupying port:
fuser -k <port>/tcp

# 2. If duplicate AlgoIQ process:
# Check for zombie or duplicate processes
ps aux | grep algoiq
# Kill the duplicate
kill -9 <duplicate-pid>

# 3. If port reassignment needed:
# Edit /etc/algoiq/<engine>/config.yaml
# port: 9190  # change from 9090
systemctl restart <engine>-execution
```

## Issue 4: Resource Exhaustion

### High CPU Usage

```bash
# Identify high CPU engines
top -b -n 1 | grep -E "ganesh|lakshmi|surya|vega|kavach|suchak|rakshak|garuda|chitragupta|manthan"

# Per-engine CPU profiling (Go pprof)
go tool pprof http://localhost:<port>/debug/pprof/profile?seconds=30

# Check for goroutine leaks
curl -s http://localhost:<port>/debug/pprof/goroutine?debug=1 | head -50
```

**Common Causes:**
- Infinite loop in strategy calculation (Ganesh)
- Exchange message flood (Surya/Garuda)
- Training job consuming GPU (Manthan)
- Audit event backlog processing (Chitragupta)

### High Memory Usage

```bash
# Memory usage by engine
ps aux --sort=-%mem | grep -E "ganesh|lakshmi|surya|vega|manthan" | head -10

# Go memory profile
go tool pprof http://localhost:<port>/debug/pprof/heap

# Check for memory leaks (compare snapshots)
curl -s http://localhost:<port>/debug/vars | jq '.memstats.HeapAlloc'
# Take second reading after 5 minutes — if significantly higher, possible leak
```

**Common Causes:**
- Unbounded cache growth (Ganesh)
- Large order book in memory (Surya)
- Model not releasing GPU memory (Manthan)
- Unflushed audit buffer (Chitragupta)

### Disk Space

```bash
# Check disk usage
df -h /var/log/algoiq/
df -h /var/lib/algoiq/

# Find large log files
du -sh /var/log/algoiq/*/ | sort -rh | head -10

# Find large data files
du -sh /var/lib/algoiq/*/ | sort -rh | head -10
```

**Resolution:**

```bash
# Rotate logs
logrotate -f /etc/logrotate.d/algoiq

# Purge old audit data (respecting retention policy)
grpcurl -plaintext -d '{"before_date": "2025-07-19"}' \
  localhost:9098 chitragupta.v1.ChitraguptaService/ArchiveAndPrune

# Clear expired cache entries
redis-cli SCAN 0 MATCH "ganesh:*" COUNT 1000 | xargs redis-cli TTL
```

## Issue 5: Common Log Patterns

### Pattern 1: "Connection Pool Exhausted"

```
Log: "failed to get connection from pool: pool exhausted"
Engine: Any engine connecting to PostgreSQL/Redis

Resolution:
- Increase pool size in /etc/algoiq/<engine>/config.yaml
  pool_max_size: 50  # increase from 25
- Check for connection leaks (connections not being returned to pool)
- Restart engine to clear leaked connections
```

### Pattern 2: "Context Deadline Exceeded"

```
Log: "gRPC call failed: context deadline exceeded"
Engine: Any engine making gRPC calls

Resolution:
- Check if target engine is healthy
- Increase timeout: /etc/algoiq/<engine>/config.yaml
  grpc_timeout_ms: 10000  # increase from 5000
- Check network latency between engines
- Check if target engine is under heavy load
```

### Pattern 3: "Redis Connection Refused"

```
Log: "dial tcp 127.0.0.1:6379: connect: connection refused"
Engine: Ganesh, Lakshmi, Suchak (cache-heavy engines)

Resolution:
- Check Redis status: systemctl status redis-server
- Restart Redis: systemctl restart redis-server
- Check Redis memory: redis-cli INFO memory
- If Redis OOM: redis-cli CONFIG SET maxmemory 2gb
```

### Pattern 4: "Failed to Write to WORM Storage"

```
Log: "WORM write failed: AccessDenied"
Engine: Chitragupta

Resolution:
- Check IAM credentials for S3/MinIO
- Verify bucket exists and Object Lock is enabled
- Check network to storage endpoint
- Switch to secondary storage if primary unreachable
```

### Pattern 5: "GPU Out of Memory"

```
Log: "CUDA error: out of memory" or "RuntimeError: CUDA out of memory"
Engine: Manthan

Resolution:
nvidia-smi  # Check GPU memory
# Reduce batch size or offload model to CPU
# Kill zombie training processes: nvidia-smi | grep python | awk '{print $5}' | xargs kill
```

### Pattern 6: "Failed to Validate JWT"

```
Log: "auth middleware: invalid token" or "JWT signature invalid"
Engine: All engines (internal auth)

Resolution:
- Check clock synchronization: timedatectl status
- JWT tokens have TTL; generate fresh token
- Check shared secret consistency across engines
```

## Engine-Specific Quick Reference

### Ganesh (9090)
| Issue | Check |
|-------|-------|
| Cache miss storm | redis-cli INFO stats; check hit rate |
| Calculation backlog | Check calc queue depth |
| NaN in indicators | Check source data for gaps |

### Lakshmi (9091)
| Issue | Check |
|-------|-------|
| Data ingestion lag | Check ingestion latency via gRPC |
| Symbol master stale | Force sync: `SyncSymbolMaster` |
| DB disk full | `df -h` on data directory |

### Surya (9092)
| Issue | Check |
|-------|-------|
| FIX session down | `ListFixSessions` gRPC call |
| Order queue building | `GetQueueDepth` |
| Latency spike | `GetLatencyStats` |

### Vega (9093)
| Issue | Check |
|-------|-------|
| Risk check timeout | Increase timeout or check Vega CPU |
| False rejections | Verify position feed is current |
| Kill-switch stuck | Check for dependent breakers |

### Kavach (9094)
| Issue | Check |
|-------|-------|
| Auth failures | Check JWT secret, certificate expiry |
| RBAC not enforcing | Verify role-permission mapping |
| SSO integration down | Check SAML/OIDC endpoint |

### Suchak (9095)
| Issue | Check |
|-------|-------|
| Email not sending | Check SMTP config |
| Slack messages failing | Verify webhook URL |
| Notification backlog | Check notification queue |

### Rakshak (9096)
| Issue | Check |
|-------|-------|
| False breaker trips | Check breach reason, adjust threshold |
| Halts cannot release | Force clear all breakers |
| Anomaly alert storm | Reduce detection sensitivity |

### Garuda (9097)
| Issue | Check |
|-------|-------|
| Protocol translation errors | Check translation stats |
| Rate limiter aggressive | Review rate limit thresholds |
| Circuit breaker open | Check upstream health |

### Chitragupta (9098)
| Issue | Check |
|-------|-------|
| Hash chain breach | `FindChainBreach`, rebuild from backup |
| WORM write failure | Check storage connectivity |
| Export timeout | Use chunked export |

### Manthan (9099)
| Issue | Check |
|-------|-------|
| GPU memory leak | `nvidia-smi`, restart if needed |
| Inference timeout | Increase timeout or optimize model |
| Training stuck | Check training progress, terminate if hung |

## Engine Restart Procedure

```bash
# Single engine restart
systemctl restart <engine>-execution

# Wait for health
sleep 5
grpcurl -plaintext localhost:<port> grpc.health.v1.Health/Check

# All engines restart (maintenance window only)
systemctl stop ganesh-analytics lakshmi-data surya-execution vega-risk \
  kavach-security suchak-notify rakshak-guard garuda-gateway \
  chitragupta-audit manthan-ai

sleep 5

systemctl start ganesh-analytics lakshmi-data surya-execution vega-risk \
  kavach-security suchak-notify rakshak-guard garuda-gateway \
  chitragupta-audit manthan-ai

sleep 10

# Verify all engines healthy
for port in $(seq 9090 9099); do
  grpcurl -plaintext -max-time 2 localhost:$port list > /dev/null 2>&1 && \
    echo "Port $port: OK" || echo "Port $port: FAIL"
done
```

## Related Documentation

- [RB_Engines.md](../12_Runbooks/RB_Engines.md) — Engine Runbook
- [TS_Connectivity.md](TS_Connectivity.md) — Connectivity Troubleshooting
- [CommonIssues.md](CommonIssues.md) — Common Issues
- [DiagnosticCommands.md](DiagnosticCommands.md) — Diagnostic Commands
