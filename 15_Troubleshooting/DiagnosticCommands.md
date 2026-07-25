# Narad Diagnostic Commands Reference

**Document Version:** 1.0
**Last Updated:** 17-Jul-2026
**Classification:** Internal
**Owner:** Operations Team

---

## Table of Contents

1. [Agent Status Commands](#1-agent-status-commands)
2. [Tunnel Diagnostic Commands](#2-tunnel-diagnostic-commands)
3. [Connection Diagnostic Commands](#3-connection-diagnostic-commands)
4. [System Diagnostic Commands](#4-system-diagnostic-commands)
5. [Network Diagnostic Commands](#5-network-diagnostic-commands)
6. [Database Diagnostic Commands](#6-database-diagnostic-commands)
7. [Log Analysis Commands](#7-log-analysis-commands)
8. [Performance Profiling Commands](#8-performance-profiling-commands)

---

## 1. Agent Status Commands

### 1.1 narad agent list

| Field | Description |
|-------|-------------|
| Purpose | List all registered agents with their current status |
| Command | narad agent list |
| Options | --status online/offline/all, --env, --format table/json/yaml |
| Expected Output | Table: ID, Name, Status, Version, Last Heartbeat, Services, Tunnels |
| What to Look For | Agents with OFFLINE status, old version, high heartbeat latency |
| Example | narad agent list --env production --status offline |

### 1.2 narad agent get

| Field | Description |
|-------|-------------|
| Purpose | Get detailed information about a specific agent |
| Command | narad agent get <agent-id> |
| Options | --format table/json/yaml, --include-metrics |
| Expected Output | Full agent details: identity, host info, labels, status, metrics |
| What to Look For | Uptime, resource usage, certificate expiry, error counts |
| Example | narad agent get ag-prod-west-001 --include-metrics |

### 1.3 narad agent health

| Field | Description |
|-------|-------------|
| Purpose | Check health status of a specific agent |
| Command | narad agent health <agent-id> |
| Options | --watch (continuous monitoring), --timeout |
| Expected Output | Status: HEALTHY/UNHEALTHY/UNKNOWN, last heartbeat timestamp, RTT latency |
| What to Look For | UNHEALTHY status, heartbeat interval exceeding 90s, high RTT |
| Example | narad agent health ag-prod-west-001 --watch |

### 1.4 narad agent logs

| Field | Description |
|-------|-------------|
| Purpose | Stream or retrieve logs from a specific agent |
| Command | narad agent logs <agent-id> |
| Options | --tail <n>, --follow, --since <duration>, --level error/warn/info/debug |
| Expected Output | Agent log entries in JSON or text format |
| What to Look For | ERROR level entries, TLS errors, connection refused, heartbeat failures |
| Example | narad agent logs ag-prod-west-001 --tail 100 --level error |

### 1.5 Local Agent Commands (on agent host)

**Check agent process:**
```
systemctl status narad-agent
ps aux | grep narad-agent
```

**Check agent version:**
```
narad-agent --version
```

**Validate agent configuration:**
```
narad-agent config validate
cat /etc/narad/agent.yaml
```

**Check agent metrics locally:**
```
curl http://localhost:9099/metrics
```

**Check agent health endpoint locally:**
```
curl http://localhost:9099/health
```

**Check SPIRE agent status:**
```
systemctl status spire-agent
spire-agent healthcheck -socketPath /run/spire/agent.sock
```

**Check agent certificate (SVID):**
```
spire-agent api fetch x509 -socketPath /run/spire/agent.sock -write /tmp/
openssl x509 -in /tmp/svid.0.pem -text -noout
```

---

## 2. Tunnel Diagnostic Commands

### 2.1 narad tunnel list

| Field | Description |
|-------|-------------|
| Purpose | List all tunnels with status |
| Command | narad tunnel list |
| Options | --agent <id>, --status active/disconnected/failed, --format table/json |
| Expected Output | Table: ID, Name, Agent, Status, Protocol, Connections, Latency, Throughput |
| What to Look For | FAILED or DISCONNECTED state, high latency, zero throughput |
| Example | narad tunnel list --agent ag-prod-west-001 --format json |

### 2.2 narad tunnel get

| Field | Description |
|-------|-------------|
| Purpose | Get detailed tunnel information |
| Command | narad tunnel get <tunnel-id> |
| Options | --include-routes, --include-config |
| Expected Output | Full details: endpoints, routes, configuration, connection stats |
| What to Look For | Certificate expiry, route configuration errors, bandwidth limits |
| Example | narad tunnel get tun-abc123 --include-routes --include-config |

### 2.3 narad tunnel metrics

| Field | Description |
|-------|-------------|
| Purpose | View tunnel performance metrics |
| Command | narad tunnel metrics <tunnel-id> |
| Options | --duration <duration>, --watch |
| Expected Output | Latency (p50, p95, p99), throughput (Mbps), error rate, active/total connections |
| What to Look For | Latency spikes >100ms, throughput drops, high error rates, >80% connection saturation |
| Example | narad tunnel metrics tun-abc123 --duration 15m |

### 2.4 narad tunnel health

| Field | Description |
|-------|-------------|
| Purpose | Check tunnel health status |
| Command | narad tunnel health <tunnel-id> |
| Options | --watch |
| Expected Output | Status: HEALTHY/DEGRADED/FAILED, connected since, last error, reconnect count |
| What to Look For | DEGRADED or FAILED status, increasing reconnect count, recent errors |
| Example | narad tunnel health tun-abc123 |

### 2.5 narad tunnel route list

| Field | Description |
|-------|-------------|
| Purpose | List routes configured for a tunnel |
| Command | narad tunnel route list <tunnel-id> |
| Options | --format table/json |
| Expected Output | Table: Route ID, Destination CIDR, Protocol, Priority, Status |
| What to Look For | Conflicting routes, routes with same CIDR but different priority |
| Example | narad tunnel route list tun-abc123 |

### 2.6 Tunnel Deep-Dive Commands (on Agent Host)

**Check tunnel connection to NCC:**
```
openssl s_client -connect ncc.narad.io:9090 -showcerts
nc -zv ncc.narad.io 9090
```

**Check tunnel proxy ports:**
```
ss -tlnp | grep narad-agent
netstat -tlnp | grep 10000
```

**Monitor tunnel traffic (requires tcpdump):**
```
tcpdump -i any port 9090 -c 100 -n
```

---

## 3. Connection Diagnostic Commands

### 3.1 narad conn list

| Field | Description |
|-------|-------------|
| Purpose | List all active connections through tunnels |
| Command | narad conn list |
| Options | --tunnel <id>, --agent <id>, --service <id>, --status active/closed/error |
| Expected Output | Table: Conn ID, Tunnel, Source, Destination, Protocol, Duration, Bytes Transferred |
| What to Look For | Connections in ERROR state, long-duration connections, high byte transfer anomalies |
| Example | narad conn list --tunnel tun-abc123 |

### 3.2 narad conn get

| Field | Description |
|-------|-------------|
| Purpose | Get detailed connection information |
| Command | narad conn get <conn-id> |
| Options | --include-stats |
| Expected Output | Full details: source/dest IPs, ports, start time, bytes in/out, latency, errors |
| What to Look For | Zero bytes transferred (stalled), high error counts, connection in CLOSE_WAIT |
| Example | narad conn get conn-xyz789 --include-stats |

### 3.3 narad conn metrics

| Field | Description |
|-------|-------------|
| Purpose | View connection-level performance metrics |
| Command | narad conn metrics <conn-id> |
| Options | --duration |
| Expected Output | Throughput (KB/s), latency (ms), retransmissions, connection state timeline |
| What to Look For | High retransmission rate (packet loss), throughput drops, state flapping |
| Example | narad conn metrics conn-xyz789 --duration 5m |

### 3.4 Local Connection Commands (on Agent Host)

**Check active connections:**
```
ss -tnp | grep narad-agent
```

**Check connection counts:**
```
ss -s
```

**Check for CLOSE_WAIT connections (potential leak):**
```
ss -tnp state close-wait | wc -l
```

**Track specific connection (requires strace):**
```
strace -p $(pgrep narad-agent) -e trace=network -f
```

---

## 4. System Diagnostic Commands

### 4.1 narad status

| Field | Description |
|-------|-------------|
| Purpose | Show overall Narad system status |
| Command | narad status |
| Options | --detailed, --env |
| Expected Output | NCC status, agent count (online/total), tunnel count, service count, recent incidents |
| What to Look For | Any component showing DEGRADED or DOWN, unusual counts |
| Example | narad status --detailed --env production |

### 4.2 narad health

| Field | Description |
|-------|-------------|
| Purpose | Run system-wide health check |
| Command | narad health |
| Options | --component <name>, --all |
| Expected Output | Per-component health: NCC, SSOC, DB, Vault, SPIRE, Kafka, Redis |
| What to Look For | Any component returning UNHEALTHY or timing out |
| Example | narad health --all |

### 4.3 Kubernetes Diagnostic Commands

**Check pod status across all namespaces:**
```
kubectl get pods -A --field-selector=status.phase!=Running
```

**Check node status:**
```
kubectl get nodes
kubectl describe node <node-name> | grep -A5 "Conditions:"
```

**Check resource usage by pods:**
```
kubectl top pods -n narad-prod --sort-by=memory
kubectl top pods -n narad-prod --sort-by=cpu
```

**Check events (recent issues):**
```
kubectl get events -n narad-prod --sort-by='.lastTimestamp' | tail -30
```

**Check pod logs for specific label:**
```
kubectl logs -n narad-prod -l app=ncc-server --tail=50 --prefix
```

**Check pod restart counts:**
```
kubectl get pods -n narad-prod -o json | jq '.items[] | {name: .metadata.name, restarts: .status.containerStatuses[].restartCount}'
```

**Check resource quota usage:**
```
kubectl describe resourcequota -n narad-prod
```

### 4.4 Vault Status Commands

```
vault status
vault read sys/health
vault operator raft list-peers
vault audit list
vault list pki/certs
```

### 4.5 SPIRE Status Commands

```
spire-server healthcheck
spire-server agent list
spire-server agent count
spire-server entry count
spire-server bundle show
```

### 4.6 cert-manager Status Commands

```
kubectl get certificates -A
kubectl get certificaterequests -A
kubectl get orders -A
kubectl get challenges -A
kubectl describe certificate <name> -n <namespace>
```

---

## 5. Network Diagnostic Commands

### 5.1 Connectivity Tests

**Basic connectivity:**
```
ping <hostname> -c 10
mtr <hostname> --report
```

**Port connectivity:**
```
nc -zv <host> <port>
nc -zv ncc.narad.io 9090
nc -zv vault.narad.svc 8200
```

**TLS/mTLS connectivity test:**
```
openssl s_client -connect <host>:<port> -showcerts -servername <host>
openssl s_client -connect ncc.narad.io:8443 -cert client.crt -key client.key -CAfile ca.pem
```

### 5.2 DNS Resolution

```
nslookup ncc.narad.io
dig ncc.narad.io
dig ncc.narad.svc
kubectl exec -n narad-prod deploy/ncc-server -- nslookup postgres-primary.narad.svc
```

### 5.3 Firewall and Routing

**Check iptables rules:**
```
iptables -L -n -v
iptables -L INPUT -n -v
iptables -L OUTPUT -n -v
```

**Check routing table:**
```
ip route show
route -n
```

**Check ARP table:**
```
arp -a
```

### 5.4 Traffic Analysis

**Capture traffic on specific port:**
```
tcpdump -i any port 9090 -w /tmp/capture.pcap -c 1000
tcpdump -i any host ncc.narad.io -w /tmp/capture.pcap
```

**Analyze captured file:**
```
tcpdump -r /tmp/capture.pcap -n | head -50
tshark -r /tmp/capture.pcap -Y "tls" -T fields -e tls.handshake.type
```

**Monitor interface statistics:**
```
ip -s link show
sar -n DEV 1 10
```

### 5.5 TLS Certificate Inspection

**Check certificate from remote host:**
```
echo | openssl s_client -connect ncc.narad.io:8443 -servername ncc.narad.io 2>/dev/null | openssl x509 -text -noout
```

**Check certificate chain:**
```
openssl s_client -connect ncc.narad.io:8443 -showcerts
```

**Check certificate expiry:**
```
echo | openssl s_client -connect ncc.narad.io:8443 2>/dev/null | openssl x509 -noout -dates
```

**Verify certificate against CA:**
```
openssl verify -CAfile ca-bundle.pem server.crt
```

**Check certificate fingerprint:**
```
openssl x509 -in cert.crt -noout -fingerprint -sha256
```

---

## 6. Database Diagnostic Commands

### 6.1 Connection Analysis

**Current connections by state:**
```
SELECT count(*), state FROM pg_stat_activity GROUP BY state;
```

**Current connections by database:**
```
SELECT datname, count(*) FROM pg_stat_activity GROUP BY datname;
```

**Current connections by user:**
```
SELECT usename, count(*) FROM pg_stat_activity GROUP BY usename;
```

**Current connections by application:**
```
SELECT application_name, count(*) FROM pg_stat_activity GROUP BY application_name;
```

**Max connections setting:**
```
SHOW max_connections;
```

### 6.2 Query Analysis

**Long-running queries:**
```
SELECT pid, now() - pg_stat_activity.query_start AS duration, query, state
FROM pg_stat_activity
WHERE state != 'idle' AND query NOT LIKE '%pg_stat%'
ORDER BY duration DESC LIMIT 20;
```

**Idle in transaction connections:**
```
SELECT pid, now() - state_change AS idle_duration, query, client_addr
FROM pg_stat_activity
WHERE state = 'idle in transaction'
ORDER BY idle_duration DESC;
```

**Blocked queries (lock tree):**
```
SELECT blocked_locks.pid AS blocked_pid,
       blocked_activity.query AS blocked_query,
       blocking_locks.pid AS blocking_pid,
       blocking_activity.query AS blocking_query
FROM pg_catalog.pg_locks blocked_locks
JOIN pg_catalog.pg_stat_activity blocked_activity ON blocked_activity.pid = blocked_locks.pid
JOIN pg_catalog.pg_locks blocking_locks
  ON blocking_locks.locktype = blocked_locks.locktype
  AND blocking_locks.database IS NOT DISTINCT FROM blocked_locks.database
  AND blocking_locks.relation IS NOT DISTINCT FROM blocked_locks.relation
  AND blocking_locks.pid != blocked_locks.pid
JOIN pg_catalog.pg_stat_activity blocking_activity ON blocking_activity.pid = blocking_locks.pid
WHERE NOT blocked_locks.granted;
```

### 6.3 Performance Analysis

**Top queries by total time (requires pg_stat_statements):**
```
SELECT queryid, calls, mean_exec_time, total_exec_time,
       substring(query, 1, 100) AS query_preview
FROM pg_stat_statements
ORDER BY total_exec_time DESC LIMIT 20;
```

**Top queries by execution count:**
```
SELECT queryid, calls, mean_exec_time,
       substring(query, 1, 100) AS query_preview
FROM pg_stat_statements
ORDER BY calls DESC LIMIT 20;
```

**Cache hit ratio:**
```
SELECT sum(heap_blks_read) AS heap_read,
       sum(heap_blks_hit) AS heap_hit,
       sum(heap_blks_hit) / (sum(heap_blks_hit) + sum(heap_blks_read))::float AS ratio
FROM pg_statio_user_tables;
```

**Index usage statistics:**
```
SELECT schemaname, relname, indexrelname, idx_scan, idx_tup_read, idx_tup_fetch
FROM pg_stat_user_indexes
ORDER BY idx_scan DESC LIMIT 20;
```

**Table sizes:**
```
SELECT relname AS table_name,
       pg_size_pretty(pg_total_relation_size(relid)) AS total_size,
       pg_size_pretty(pg_relation_size(relid)) AS table_size,
       pg_size_pretty(pg_total_relation_size(relid) - pg_relation_size(relid)) AS index_size
FROM pg_catalog.pg_statio_user_tables
ORDER BY pg_total_relation_size(relid) DESC LIMIT 20;
```

**Database size:**
```
SELECT pg_database.datname, pg_size_pretty(pg_database_size(pg_database.datname))
FROM pg_database ORDER BY pg_database_size(pg_database.datname) DESC;
```

### 6.4 Maintenance Commands

**Analyze (update statistics):**
```
ANALYZE <table_name>;
ANALYZE VERBOSE;
```

**Vacuum:**
```
VACUUM ANALYZE <table_name>;
VACUUM FULL <table_name>;  -- Caution: locks table
```

**Check for dead tuples:**
```
SELECT relname, n_live_tup, n_dead_tup, 
       CASE WHEN n_live_tup > 0 THEN round(n_dead_tup::numeric / n_live_tup * 100, 2) ELSE 0 END AS dead_ratio
FROM pg_stat_user_tables
ORDER BY n_dead_tup DESC LIMIT 10;
```

**Reindex:**
```
REINDEX TABLE CONCURRENTLY <table_name>;
REINDEX INDEX CONCURRENTLY <index_name>;
```

**Kill a specific connection:**
```
SELECT pg_terminate_backend(<pid>);
```

**Cancel a specific query:**
```
SELECT pg_cancel_backend(<pid>);
```

### 6.5 Replication Status

**Check replication status:**
```
SELECT * FROM pg_stat_replication;
```

**Check replication lag:**
```
SELECT client_addr, state,
       pg_wal_lsn_diff(pg_current_wal_lsn(), sent_lsn) AS send_lag_bytes,
       pg_wal_lsn_diff(pg_current_wal_lsn(), write_lsn) AS write_lag_bytes,
       pg_wal_lsn_diff(pg_current_wal_lsn(), flush_lsn) AS flush_lag_bytes,
       pg_wal_lsn_diff(pg_current_wal_lsn(), replay_lsn) AS replay_lag_bytes
FROM pg_stat_replication;
```

---

## 7. Log Analysis Commands

### 7.1 Kubernetes Logs

**Tail NCC server logs:**
```
kubectl logs -n narad-prod deploy/ncc-server --tail=100 -f
```

**Tail SSOC server logs:**
```
kubectl logs -n narad-prod deploy/ssoc-server --tail=100 -f
```

**Tail API Gateway logs:**
```
kubectl logs -n narad-prod deploy/api-gateway --tail=100 -f
```

**Tail Tunnel Gateway logs:**
```
kubectl logs -n narad-prod deploy/tunnel-gateway --tail=100 -f
```

**Filter logs by pattern:**
```
kubectl logs -n narad-prod deploy/ncc-server --tail=500 | grep -i "error\|fail\|exception"
```

**Logs since specific time:**
```
kubectl logs -n narad-prod deploy/ncc-server --since=30m
```

**Logs from all pods of a deployment:**
```
kubectl logs -n narad-prod -l app=ncc-server --tail=50 --prefix
```

**Logs from a specific container (multi-container pod):**
```
kubectl logs -n narad-prod deploy/ncc-server -c vault-agent --tail=50
```

### 7.2 Loki (LogQL) Queries

**Query recent application errors:**
```
logcli query '{app="ncc-server"} |= "ERROR"' --limit=100 --from=1h
```

**Query audit logs for a specific user:**
```
logcli query '{app="ncc-server", log_type="audit"} | json | user_id="user-12345"' --limit=100
```

**Query agent heartbeat failures:**
```
logcli query '{app="ncc-server"} |~ "heartbeat.*failed"' --from=30m
```

**Query by severity level:**
```
logcli query '{app="ncc-server"} | json | severity="ERROR"' --limit=50
```

**Count errors over time:**
```
logcli query 'sum(count_over_time({app="ncc-server"} |= "ERROR" [5m]))' --from=1h
```

**Query tunnel disconnection events:**
```
logcli query '{app="tunnel-gateway"} |~ "disconnect|close"' --from=30m
```

### 7.3 Local Log Files

**View agent logs:**
```
tail -f /var/log/narad/agent.log
journalctl -u narad-agent -f
```

**View NCC server logs (on server):**
```
tail -f /var/log/narad/ncc-server.log
tail -f /var/log/narad/ncc-server-error.log
```

**Search logs for specific error:**
```
grep -r "ERR_CERT_EXPIRED" /var/log/narad/
grep -r "connection refused" /var/log/narad/ | tail -30
```

**Count error occurrences by type:**
```
grep -h "error_type" /var/log/narad/ncc-server.log | jq -r '.error_type' | sort | uniq -c | sort -rn
```

**Extract specific fields from JSON logs:**
```
cat /var/log/narad/ncc-server.log | jq 'select(.severity=="ERROR") | {timestamp, message, error_type}'
```

### 7.4 Audit Log Queries

**Search audit logs (via narad CLI):**
```
narad audit search --user user-12345 --from "2026-07-16T00:00:00Z" --to "2026-07-17T00:00:00Z"
```

**Filter by event type:**
```
narad audit search --event-type authentication.failed --from 1h
```

**Filter by severity:**
```
narad audit search --severity high,critical --from 24h
```

**Export audit logs:**
```
narad audit export --from "2026-07-01T00:00:00Z" --to "2026-07-17T00:00:00Z" --format json --output audit-export.json
```

---

## 8. Performance Profiling Commands

### 8.1 Go Profiling (pprof)

**Goroutine dump:**
```
curl http://localhost:9091/debug/pprof/goroutine?debug=1 > goroutines.txt
cat goroutines.txt | head -50
```

**Heap profile:**
```
curl http://localhost:9091/debug/pprof/heap -o heap.prof
go tool pprof heap.prof
# Interactive: top, list <function>, web, pdf
```

**CPU profile (30 second sample):**
```
curl http://localhost:9091/debug/pprof/profile?seconds=30 -o cpu.prof
go tool pprof -http=:8080 cpu.prof
```

**Allocs profile:**
```
curl http://localhost:9091/debug/pprof/allocs -o allocs.prof
go tool pprof allocs.prof
```

**Block profile (contention):**
```
curl http://localhost:9091/debug/pprof/block -o block.prof
go tool pprof block.prof
```

**Mutex profile:**
```
curl http://localhost:9091/debug/pprof/mutex -o mutex.prof
go tool pprof mutex.prof
```

**Goroutine count:**
```
curl -s http://localhost:9091/debug/pprof/goroutine?debug=1 | head -1
```

**Compare two heap profiles (memory leak detection):**
```
go tool pprof -http=:8080 -base heap-before.prof heap-after.prof
```

### 8.2 JVM Profiling (Java Components)

**Thread dump:**
```
jcmd <pid> Thread.print
jstack <pid> > thread_dump.txt
```

**Heap dump:**
```
jcmd <pid> GC.heap_dump /tmp/heap.hprof
jmap -dump:live,format=b,file=/tmp/heap.hprof <pid>
```

**GC statistics:**
```
jstat -gc <pid> 1000 10
jstat -gcutil <pid> 1000
```

**JFR recording (30 second):**
```
jcmd <pid> JFR.start duration=30s filename=/tmp/recording.jfr
```

**Thread count:**
```
jcmd <pid> Thread.print | grep "Thread-" | wc -l
```

### 8.3 System-Level Profiling

**Process CPU and memory (top processes):**
```
top -bn1 -o %CPU | head -20
top -bn1 -o %MEM | head -20
```

**Process details:**
```
ps aux --sort=-%cpu | head -20
ps aux --sort=-%mem | head -20
```

**File descriptors by process:**
```
ls /proc/<pid>/fd | wc -l
lsof -p <pid> | wc -l
```

**Thread count by process:**
```
ps -eo nlwp,pid,cmd --sort=-nlwp | head -20
```

**I/O statistics:**
```
iotop -o -b -n 1
iostat -x 1 5
```

**Memory usage details:**
```
free -h
cat /proc/meminfo
vmstat 1 5
```

### 8.4 Container-Specific Profiling

**Container resource usage:**
```
kubectl top pods -n narad-prod
kubectl top pods -n narad-prod --containers
```

**Container resource limits vs usage:**
```
kubectl describe pod <pod-name> -n narad-prod | grep -A5 "Limits\|Requests"
```

**Container restart history:**
```
kubectl describe pod <pod-name> -n narad-prod | grep -A10 "Last State\|Restart Count"
```

**Container events:**
```
kubectl describe pod <pod-name> -n narad-prod | grep -A50 "Events:"
```

### 8.5 gRPC Profiling

**Check gRPC channel states (via metrics):**
```
curl -s http://ncc-primary.narad.svc:9091/metrics | grep grpc_server
```

**gRPC reflection (list available services):**
```
grpcurl -insecure ncc-primary.narad.svc:9090 list
```

**gRPC health check:**
```
grpcurl -insecure ncc-primary.narad.svc:9090 grpc.health.v1.Health/Check
```

### 8.6 Tracing Commands

**Query traces in Tempo (via Grafana Explore):**
Navigate to Grafana -> Explore -> Tempo datasource

**Common trace queries:**
- Query: { .service.name = "ncc-server" && duration > 1s }
- Query: { .service.name = "ncc-server" && status.code = 2 } (errors)
- Query by trace ID from application log

**Extract trace ID from logs:**
```
grep "trace_id" /var/log/narad/ncc-server.log | tail -5 | jq -r '.trace_id'
```

---

## Appendix A: Quick Diagnostic Flows

### Flow 1: Agent Offline Investigation

```
1. narad agent list --status offline           -- Identify offline agent
2. narad agent get <id> --include-metrics      -- Get details and last known state
3. narad agent health <id>                     -- Check current health
4. ssh to agent host
5. systemctl status narad-agent                -- Check process
6. journalctl -u narad-agent -n 50             -- Check recent logs
7. systemctl status spire-agent                -- Check SPIRE agent
8. nc -zv ncc.narad.io 9090                    -- Test connectivity
9. openssl s_client -connect ncc.narad.io:9090 -- Test mTLS
```

### Flow 2: High Latency Investigation

```
1. narad status                                 -- Check overall health
2. narad tunnel list                            -- Identify affected tunnels
3. narad tunnel metrics tun-abc123 --duration 15m -- Check tunnel performance
4. kubectl top pods -n narad-prod                -- Check resource usage
5. curl http://localhost:9091/debug/pprof/profile?seconds=30 -o cpu.prof  -- CPU profile
6. Check database: SELECT * FROM pg_stat_activity WHERE state='active' AND query_start < now() - '30s'::interval;
7. kubectl logs -n narad-prod -l app=ncc-server --tail=200 | grep -i "slow\|timeout\|error"
8. Open Tempo/Grafana - search for slow traces
```

### Flow 3: Certificate Issue Investigation

```
1. narad cert list --expiring-within 24h        -- Find expiring certs
2. openssl x509 -in /etc/narad/tls/ncc-server.crt -noout -dates  -- Check server cert
3. kubectl logs -n narad-prod deploy/ncc-server -c vault-agent --tail=50  -- Check Vault agent
4. vault status                                  -- Check Vault
5. kubectl get certificates -A                   -- Check cert-manager state
6. spire-server agent list                       -- Check SPIRE agent list
```

---

**Document Maintainer:** Operations Team
**Review Cycle:** Updated with each release
**Next Review:** October 2026
