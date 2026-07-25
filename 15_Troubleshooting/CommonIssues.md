# Narad Common Issues and Solutions

**Document Version:** 1.0
**Last Updated:** 17-Jul-2026
**Classification:** Internal
**Owner:** Operations Team

---

## Table of Contents

1. [Agent Registration Failure](#1-agent-registration-failure)
2. [Tunnel Establishment Failure](#2-tunnel-establishment-failure)
3. [High Latency](#3-high-latency)
4. [Certificate Expired](#4-certificate-expired)
5. [Authentication Failure](#5-authentication-failure)
6. [Service Not Discoverable](#6-service-not-discoverable)
7. [Connection Timeout](#7-connection-timeout)
8. [Memory Usage High](#8-memory-usage-high)
9. [CPU Usage High](#9-cpu-usage-high)
10. [Database Connection Pool Exhausted](#10-database-connection-pool-exhausted)
11. [Agent Heartbeat Timeout](#11-agent-heartbeat-timeout)
12. [API Rate Limiting](#12-api-rate-limiting)
13. [Vault Unavailable](#13-vault-unavailable)
14. [SPIRE Server Issues](#14-spire-server-issues)
15. [Kafka Consumer Lag](#15-kafka-consumer-lag)

---

## 1. Agent Registration Failure

### Symptoms

- `narad agent register` command returns error
- New agent does not appear in agent list
- NCC logs show `ERR_AGENT_REGISTRATION_FAILED`
- SPIRE Server logs show attestation errors
- Agent logs show "Failed to obtain SVID"

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Invalid or expired bootstrap token | High | Bootstrap token was generated more than 1 hour ago or already used |
| SPIRE Server unreachable | Medium | Network issue between agent host and SPIRE Server |
| Node attestation failed | Medium | Agent running on unauthorized host or attestation data invalid |
| Agent ID already exists | Low | Another agent with same ID is already registered |
| SPIRE agent not running on agent host | High | SPIRE agent process is not started or crashed |
| Clock skew between agent and SPIRE Server | Medium | Time difference greater than 30 seconds |
| Trust bundle not available | Low | Agent cannot retrieve trust bundle from SPIRE |

### Diagnostic Steps

**Step 1: Check bootstrap token validity**

```bash
narad agent token get <token-id>
# Verify: Status is "unused" and not expired
```

**Step 2: Check agent host connectivity**

```bash
# From agent host
ping spire-server.narad.svc
nc -zv spire-server.narad.svc 8081
curl -k https://spire-server.narad.svc:8081
```

**Step 3: Check SPIRE agent status on agent host**

```bash
systemctl status spire-agent
journalctl -u spire-agent -n 50 --no-pager
```

**Step 4: Check SPIRE Server logs**

```bash
kubectl logs -n narad-system deploy/spire-server --tail=100 | grep -i "error\|attest\|<agent-id>"
```

**Step 5: Check clock synchronization**

```bash
# On agent host
timedatectl status
# Verify NTP is active and time difference is minimal

# Compare with SPIRE Server
kubectl exec -n narad-system deploy/spire-server -- date -u
```

**Step 6: Verify agent host meets attestation requirements**

```bash
# For AWS node attestation
curl -s http://169.254.169.254/latest/dynamic/instance-identity/document

# For join token attestation
# Verify join token matches the bootstrap token
```

### Resolution

**Resolution 1: Generate new bootstrap token**

```bash
narad agent token generate --agent-id ag-prod-001 --ttl 2h
# Copy new token to agent host
narad agent register --bootstrap-token <new-token> --agent-id ag-prod-001 --force
```

**Resolution 2: Restart SPIRE agent**

```bash
systemctl restart spire-agent
systemctl status spire-agent
```

**Resolution 3: Fix clock skew**

```bash
systemctl restart chronyd  # or ntpd
# Wait for sync
chronyc tracking
```

**Resolution 4: Deregister and re-register**

```bash
narad agent deregister ag-prod-001 --force
narad agent token generate --agent-id ag-prod-001
narad agent register --bootstrap-token <token> --agent-id ag-prod-001
```

**Resolution 5: Check SPIRE registration entry**

```bash
kubectl exec -n narad-system deploy/spire-server -- \
  spire-server entry show -spiffeID spiffe://narad.io/agent/ag-prod-001

# If entry does not exist, it may have been cleaned up - re-register
```

### Prevention

- Implement bootstrap token expiry monitoring alerts
- Configure NTP on all agent hosts as a prerequisite
- Use cloud-init / user-data scripts for automated agent installation
- Monitor SPIRE Server health as part of platform monitoring
- Set up agent registration retry logic with exponential backoff in agent binary

---

## 2. Tunnel Establishment Failure

### Symptoms

- Tunnel status shows "FAILED" or "CONNECTING" but never "ACTIVE"
- `narad tunnel create` returns timeout error
- Agent logs show "Failed to establish tunnel" or "Connection refused"
- NCC logs show `ERR_TUNNEL_CREATE_FAILED`
- Service behind agent is unreachable

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Tunnel Gateway unreachable | High | Network/firewall blocking agent-to-gateway connectivity |
| Agent SVID expired or invalid | Medium | SPIRE agent not renewing SVID properly |
| Agent host firewall blocking outbound connection | Medium | Egress firewall rules preventing tunnel connection |
| Route conflict with existing tunnels | Low | Overlapping CIDR routes |
| Tunnel Gateway capacity exhausted | Low | Too many tunnels or connections |
| mTLS handshake failure | Medium | Certificate chain validation fails |
| Bandwidth or rate limit exceeded | Low | Tunnel throughput limit hit |

### Diagnostic Steps

**Step 1: Check agent network connectivity to Tunnel Gateway**

```bash
# From agent host
nc -zv tunnel-gw.narad.svc 9091
openssl s_client -connect tunnel-gw.narad.svc:9091 \
  -cert /run/spire/agent/svid.pem \
  -key /run/spire/agent/key.pem \
  -CAfile /run/spire/bundle.pem
```

**Step 2: Check agent SVID status**

```bash
# On agent host
spire-agent api fetch x509 -socketPath /run/spire/agent.sock
openssl x509 -in /tmp/svid.pem -text -noout | grep -A2 "Validity"
```

**Step 3: Check agent logs**

```bash
journalctl -u narad-agent -n 100 --no-pager | grep -i "tunnel\|error\|fail"
# Or
tail -100 /var/log/narad/agent-tunnel.log
```

**Step 4: Check Tunnel Gateway status**

```bash
kubectl get pods -n narad-prod -l app=tunnel-gateway
kubectl logs -n narad-prod deploy/tunnel-gateway --tail=100 | grep -i "error\|<agent-id>"
```

**Step 5: Check NCC logs for tunnel errors**

```bash
kubectl logs -n narad-prod deploy/ncc-server --tail=200 | grep "tunnel.*<agent-id>"
```

**Step 6: Verify TLS/mTLS configuration**

```bash
# On agent host
openssl verify -CAfile /run/spire/bundle.pem /run/spire/agent/svid.pem

# Check if trust bundle contains expected CAs
openssl crl2pkcs7 -nocrl -certfile /run/spire/bundle.pem | \
  openssl pkcs7 -print_certs -text -noout | grep "Subject:"
```

### Resolution

**Resolution 1: Force reconnect the tunnel**

```bash
narad tunnel reconnect tun-abc123 --force
```

**Resolution 2: Delete and recreate the tunnel**

```bash
narad tunnel delete tun-abc123
narad tunnel create --agent ag-prod-001 --name "prod-tunnel-1" --protocol tcp
```

**Resolution 3: Restart agent**

```bash
# On agent host
systemctl restart narad-agent
# Wait 30 seconds, then verify
narad agent health ag-prod-001
```

**Resolution 4: Regenerate agent SVID**

```bash
# On agent host
systemctl stop narad-agent
rm -f /run/spire/agent/*
systemctl start spire-agent
systemctl start narad-agent
```

**Resolution 5: Scale Tunnel Gateway if capacity issue**

```bash
kubectl scale deploy/tunnel-gateway -n narad-prod --replicas=5
```

**Resolution 6: Check and fix firewall rules**

```bash
# Verify egress on port 9091 from agent host to tunnel-gw.narad.svc
iptables -L OUTPUT -v -n | grep 9091
# If blocked, add rule or request firewall change
```

### Prevention

- Monitor tunnel creation success rate via Prometheus metrics
- Configure tunnel connection retry with exponential backoff in agent
- Set up alerts for tunnel gateway capacity approaching limits
- Implement health probes that verify tunnel connectivity
- Use multiple Tunnel Gateway replicas for high availability

---

## 3. High Latency

### Symptoms

- API response times greater than 1 second (normal: less than 200ms)
- Tunnel latency metrics show spikes
- NCC dashboard shows elevated p95/p99 latency
- Users report slow UI and delayed operations
- Service-to-service calls timing out

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Network congestion between agent and NCC | High | Peak traffic hours or network issues |
| Database query performance degradation | High | Missing indexes, large scans, lock contention |
| Insufficient resources (CPU/Memory) | Medium | Component running near capacity |
| Garbage collection pauses | Medium | JVM or Go GC taking too long |
| Connection pool exhaustion | Medium | Too many concurrent requests |
| Slow downstream service | Medium | Upstream dependency responding slowly |
| Large payload sizes | Low | Unusually large request/response bodies |
| TLS session cache miss | Low | Frequent new TLS handshakes |

### Diagnostic Steps

**Step 1: Identify the bottleneck component**

```bash
# Check latency distribution across services
narad service metrics --type latency --duration 15m

# Use tracing to identify slow spans
# Open Jaeger/Tempo UI, search for traces with duration > 1s
```

**Step 2: Check network latency**

```bash
# From agent host to NCC
ping ncc.narad.io -c 20
mtr ncc.narad.io --report

# Check tunnel latency
narad tunnel metrics tun-abc123 | grep latency
```

**Step 3: Check database performance**

```sql
-- Check active queries
SELECT pid, now() - pg_stat_activity.query_start AS duration, query, state
FROM pg_stat_activity
WHERE state != 'idle'
ORDER BY duration DESC;

-- Check for locks
SELECT blocked_locks.pid AS blocked_pid, 
       blocking_locks.pid AS blocking_pid,
       blocked_activity.query AS blocked_query
FROM pg_catalog.pg_locks blocked_locks
JOIN pg_catalog.pg_locks blocking_locks 
  ON blocking_locks.locktype = blocked_locks.locktype
WHERE NOT blocked_locks.granted;
```

**Step 4: Check component resource usage**

```bash
# CPU/Memory for NCC
kubectl top pods -n narad-prod -l app=ncc-server

# Container-level profiling
kubectl exec -n narad-prod deploy/ncc-server -- curl http://localhost:9091/debug/pprof/goroutine?debug=1
```

**Step 5: Check GC pauses**

```bash
# For Go-based components
curl http://localhost:9091/debug/pprof/heap > heap.prof
go tool pprof heap.prof

# For Java-based components
kubectl exec -n narad-prod deploy/ncc-server -- jstat -gcutil 1 1000 5
```

### Resolution

**Resolution 1: Scale the affected component**

```bash
kubectl scale deploy/ncc-server -n narad-prod --replicas=5
```

**Resolution 2: Add database indexes**

```sql
-- After identifying slow queries via pg_stat_statements
CREATE INDEX CONCURRENTLY idx_audit_timestamp ON audit_logs(timestamp);
CREATE INDEX CONCURRENTLY idx_agent_heartbeat_time ON agent_heartbeats(agent_id, timestamp);
```

**Resolution 3: Optimize connection pooling**

```yaml
# Increase pool sizes temporarily
database:
  max_connections: 200
  min_idle_connections: 20
```

**Resolution 4: Enable response compression**

```yaml
# In API Gateway config
compression:
  enabled: true
  min_size: 1024
  level: 6
```

**Resolution 5: Route traffic away from affected region**

```bash
narad tunnel route remove tun-us-east --dest 0.0.0.0/0
# Traffic will route through alternate tunnels
```

### Prevention

- Set up latency SLO alerts (p95 less than 500ms, p99 less than 1s)
- Implement circuit breakers for downstream dependencies
- Regular performance testing and capacity planning
- Database query performance monitoring (pg_stat_statements)
- Auto-scaling policies based on latency metrics
- Distributed tracing enabled for all services

---

## 4. Certificate Expired

### Symptoms

- mTLS handshake failures across services
- `ERR_CERT_EXPIRED` in application logs
- Agents disconnected from NCC
- Services failing to communicate
- API returning 503 errors
- Prometheus alert "CertExpiryCritical" or "CertExpired" firing

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Auto-renewal failed | High | Vault agent or SPIRE agent failed to renew certificates |
| Vault unavailable during renewal window | Medium | Vault was down when renewal was attempted |
| SPIRE Server unavailable | Medium | SPIRE was down when SVID needed renewal |
| Time synchronization issue | Medium | Clock skew causing cert to appear already expired |
| cert-manager challenge failure | Medium | ACME DNS/HTTP challenge failed for Ingress certs |
| Disk full on agent/server | Low | Renewal couldn't write new cert files |
| Manual certificate never renewed | Low | Non-automated certificate (client cert) expired |

### Diagnostic Steps

**Step 1: Identify which certificate expired**

```bash
# Check all certificates expiry
narad cert list --expiring-within 1h

# Check server certificate
openssl x509 -in /etc/narad/tls/ncc-server.crt -text -noout | grep -A2 "Validity"

# Check agent SVID
openssl s_client -connect ncc.narad.io:9090 2>&1 | openssl x509 -noout -dates
```

**Step 2: Check renewal automation status**

```bash
# Check Vault agent logs
journalctl -u vault-agent -n 50

# Check SPIRE agent status
systemctl status spire-agent
journalctl -u spire-agent -n 50 | grep -i "svid\|renew\|error"

# Check cert-manager status
kubectl get certificaterequests -A
kubectl describe certificate ncc-narad-io -n narad-prod
```

**Step 3: Check for disk space issues**

```bash
df -h /etc/narad/tls/
df -h /run/spire/
```

**Step 4: Check time synchronization**

```bash
timedatectl status
date -u
# Compare with actual UTC time
```

### Resolution

**Resolution 1: Force certificate renewal (automated certs)**

```bash
# Force SPIRE SVID rotation
spire-agent api fetch x509 -socketPath /run/spire/agent.sock -write /run/spire/agent/

# Force Vault PKI renewal
vault write pki/issue/server common_name="ncc-primary.narad.svc" ttl="2160h" > renewed.json
jq -r '.data.certificate' renewed.json > /etc/narad/tls/ncc-server.crt
jq -r '.data.private_key' renewed.json > /etc/narad/tls/ncc-server.key
systemctl reload ncc-server
```

**Resolution 2: Manually issue new certificate**

```bash
# Server certificate
vault write -format=json pki/issue/server \
  common_name="ncc-primary.narad.svc" \
  alt_names="ncc.narad.io" \
  ttl="2160h" | jq -r '.data' > cert-data.json

jq -r '.certificate' cert-data.json | sudo tee /etc/narad/tls/ncc-server.crt
jq -r '.private_key' cert-data.json | sudo tee /etc/narad/tls/ncc-server.key
sudo systemctl reload ncc-server
```

**Resolution 3: Restart certificate management services**

```bash
# Restart Vault agent
systemctl restart vault-agent

# Restart SPIRE agent
systemctl restart spire-agent

# Verify new certs obtained
sleep 10
openssl x509 -in /etc/narad/tls/ncc-server.crt -noout -dates
```

**Resolution 4: Re-register agent (for agent SVID)**

```bash
narad agent deregister ag-prod-001 --force
narad agent token generate --agent-id ag-prod-001
# On agent host:
narad agent register --bootstrap-token <token> --agent-id ag-prod-001
```

**Resolution 5: Fix time skew and force renew**

```bash
systemctl restart chronyd
chronyc waitsync
# Then trigger renewal
```

### Prevention

- Configure certificate expiry monitoring with multiple alert thresholds (30d, 7d, 24h)
- Implement health check that fails when cert is within 2x renewal window but not renewed
- Set up auto-restart for renewal agents on failure
- Monitor disk usage on cert storage paths
- NTP mandatory on all hosts
- Run certificate expiry drill quarterly

---

## 5. Authentication Failure

### Symptoms

- API returns 401 Unauthorized or 403 Forbidden
- `narad login` command fails
- JWT token rejected despite being valid
- SSO redirect loop
- `ERR_AUTH_TOKEN_EXPIRED` or `ERR_AUTH_TOKEN_INVALID` in logs

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Token expired | High | JWT TTL is 15 minutes, needs refresh |
| API key expired or revoked | Medium | Key reached its configured expiry |
| MFA not completed | Medium | MFA required but not provided |
| User account suspended | Medium | Account deactivated by admin |
| Role binding expired | Medium | RBAC role assignment expired |
| OIDC provider unavailable | Low | Azure AD / Okta is down |
| Clock skew | Low | Time mismatch invalidates token timestamps |
| Token used for wrong audience | Low | Token was issued for different service |

### Diagnostic Steps

**Step 1: Check error response details**

```bash
curl -v https://api.narad.io/v1/agents \
  -H "Authorization: Bearer $TOKEN" 2>&1 | grep -i "www-authenticate\|error"
```

**Step 2: Inspect JWT claims**

```bash
# Decode JWT (don't trust the payload, just inspect)
echo $TOKEN | cut -d'.' -f2 | base64 -d 2>/dev/null | jq .

# Check key claims
# - exp: Should be in the future
# - iat: Should be in the past
# - iss: Should match expected issuer
# - aud: Should match target service
```

**Step 3: Check user account status**

```bash
narad user get <user-id>
# Check: status is "active", not "suspended" or "deactivated"
```

**Step 4: Check role bindings**

```bash
narad user role list <user-id>
# Verify user has expected role bindings
# Check binding expiry dates
```

**Step 5: Check OIDC provider**

```bash
# For Azure AD
curl https://login.microsoftonline.com/{tenant-id}/v2.0/.well-known/openid-configuration
# Verify provider is responding
```

**Step 6: Verify clock sync**

```bash
date -u
timedatectl status
```

### Resolution

**Resolution 1: Refresh the token**

```bash
# If using API
curl -X POST https://api.narad.io/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "<refresh-token>"}'

# If using CLI
narad login --refresh
```

**Resolution 2: Generate new API key**

```bash
narad secret create --name api-key-replacement --type api-key --user <user-id>
# Update client to use new key
```

**Resolution 3: Re-complete MFA**

```bash
narad login  # Will prompt for MFA if required
```

**Resolution 4: Re-enable user account**

```bash
narad user activate <user-id>  # Admin only
```

**Resolution 5: Re-assign role bindings**

```bash
narad user role add <user-id> developer --scope project=talkdelta
```

**Resolution 6: Fix clock and re-authenticate**

```bash
systemctl restart chronyd
chronyc waitsync
narad login
```

### Prevention

- Implement proactive token refresh in client SDKs
- Set up user session monitoring and proactive refresh
- Configure MFA with remember-me (30 day) for trusted devices
- Monitor Auth Service health and OIDC provider availability
- Alert on unusual authentication failure rates
- NTP mandatory on all components

---

## 6. Service Not Discoverable

### Symptoms

- Service not appearing in service registry
- `narad service list` does not show the service
- `ERR_SERVICE_NOT_FOUND` in logs
- Client cannot connect to expected service endpoint
- Service health checks failing

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Agent not registered or offline | High | Agent hosting the service is disconnected |
| Service registration failed | High | Service failed to register with NCC |
| Health check failing | Medium | Service registered but health check failing |
| Service labels/tags mismatch | Medium | Querying with wrong labels |
| Scope restriction | Medium | User doesn't have access to the service's scope |
| Service Registry inconsistency | Low | Data corruption or replication lag |
| TTL expired without re-registration | Medium | Service registration TTL lapsed |

### Diagnostic Steps

**Step 1: Check agent status**

```bash
narad agent get <agent-id>
narad agent health <agent-id>
# Ensure agent is ONLINE
```

**Step 2: Check service registration**

```bash
narad service list --agent <agent-id>
# Should show all services registered by this agent
```

**Step 3: Check service health checks**

```bash
narad service health <service-id>
# Check last health check time and status

# Manual health check from agent
curl http://<service-host>:<service-port>/health
```

**Step 4: Check Service Registry directly**

```bash
# Query Consul/NCC Service Registry
curl -s https://ncc-primary.narad.svc:8443/api/v1/services | jq '.services[] | select(.name=="<service-name>")'
```

**Step 5: Verify query parameters**

```bash
# Check labels
narad service list --labels env=production,team=engineering

# Are you filtering out the service?
narad service list --all
```

**Step 6: Check scope permissions**

```bash
narad whoami
# Verify you have access to the service's scope
narad user role list
```

### Resolution

**Resolution 1: Re-register the service**

```bash
# On agent host
narad service register \
  --name "talkdelta-api" \
  --host 127.0.0.1 \
  --port 8080 \
  --tags "production,engineering,api" \
  --health-check-url "http://127.0.0.1:8080/health"
```

**Resolution 2: Restore agent connectivity**

```bash
# If agent is offline
narad agent restart <agent-id>
# Wait for agent to reconnect
narad agent health <agent-id>
```

**Resolution 3: Fix health check endpoint**

```bash
# Verify the health endpoint is accessible
curl -v http://<service-host>:<service-port>/health
# Expected: HTTP 200

# Update service with correct health check URL
narad service update <service-id> --health-check-url "http://correct-host:8080/health"
```

**Resolution 4: Fix TTL configuration**

```bash
narad service update <service-id> --ttl 60s --auto-reregister
```

**Resolution 5: Sync Service Registry**

```bash
# Force Service Registry leader election and sync
# (internal NCC operation)
narad system registry-sync
```

### Prevention

- Configure service auto-registration on startup
- Set appropriate TTL with auto-renewal
- Implement health check endpoints returning detailed status
- Monitor service registration success rate
- Set up alerts for services with failing health checks
- Use consistent labeling conventions across all services

---

## 7. Connection Timeout

### Symptoms

- API calls return `504 Gateway Timeout` or `DEADLINE_EXCEEDED`
- Client connections dropping after waiting
- `context deadline exceeded` in logs
- Operations failing after consistent delay (30s, 60s, etc.)
- Users report operations hanging and then failing

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Downstream service unresponsive | High | Called service not responding in time |
| Network latency spike | Medium | Transient network issue |
| Request processing taking too long | Medium | Complex query or computation |
| Connection pool full | Medium | All connections busy, queuing |
| Load balancer timeout | Medium | LB timeout shorter than application timeout |
| Deadlock in database | Low | Two transactions waiting on each other |
| Infinite loop in application code | Low | Request never completes |
| Firewall dropping idle connections | Low | Stateful firewall clearing long-idle connections |

### Diagnostic Steps

**Step 1: Identify where timeout occurs**

```bash
# Check distributed traces
# Jaeger/Tempo: Filter by duration > timeout_value

# Check which component is timing out
curl -v --max-time 10 https://api.narad.io/v1/agents 2>&1
```

**Step 2: Check downstream service health**

```bash
narad service health <downstream-service-id>
narad service metrics <downstream-service-id> | grep -i "latency\|timeout\|error"
```

**Step 3: Check connection pools**

```bash
# NCC connection pool metrics
curl -s http://ncc-primary.narad.svc:9091/metrics | grep "pool.*wait\|pool.*timeout"

# Database connections
SELECT count(*) FROM pg_stat_activity;
SELECT count(*), state FROM pg_stat_activity GROUP BY state;
```

**Step 4: Check for database locks**

```sql
SELECT 
  blocked_locks.pid AS blocked_pid,
  blocked_activity.query AS blocked_query,
  blocking_locks.pid AS blocking_pid,
  blocking_activity.query AS blocking_query,
  blocked_activity.query_start - now() AS blocked_duration
FROM pg_catalog.pg_locks blocked_locks
JOIN pg_catalog.pg_stat_activity blocked_activity ON blocked_activity.pid = blocked_locks.pid
JOIN pg_catalog.pg_locks blocking_locks
  ON blocking_locks.locktype = blocked_locks.locktype
  AND blocking_locks.database IS NOT DISTINCT FROM blocked_locks.database
  AND blocking_locks.relation IS NOT DISTINCT FROM blocked_locks.relation
  AND blocking_locks.page IS NOT DISTINCT FROM blocked_locks.page
  AND blocking_locks.tuple IS NOT DISTINCT FROM blocked_locks.tuple
  AND blocking_locks.virtualxid IS NOT DISTINCT FROM blocked_locks.virtualxid
  AND blocking_locks.transactionid IS NOT DISTINCT FROM blocked_locks.transactionid
  AND blocking_locks.classid IS NOT DISTINCT FROM blocked_locks.classid
  AND blocking_locks.objid IS NOT DISTINCT FROM blocked_locks.objid
  AND blocking_locks.objsubid IS NOT DISTINCT FROM blocked_locks.objsubid
  AND blocking_locks.pid != blocked_locks.pid
JOIN pg_catalog.pg_stat_activity blocking_activity ON blocking_activity.pid = blocking_locks.pid
WHERE NOT blocked_locks.granted;
```

**Step 5: Check timeout configuration**

```bash
# Check various timeout settings
narad config show | grep -i timeout
# Verify: gRPC timeout, DB timeout, HTTP client timeout
```

### Resolution

**Resolution 1: Increase timeout (temporary)**

```yaml
# NCC server config
server:
  read_timeout: 120s
  write_timeout: 120s
  grpc_timeout: 120s

database:
  statement_timeout: 60000  # 60 seconds
  connection_timeout: 30s
```

**Resolution 2: Fix downstream service**

```bash
# Restart unresponsive downstream
narad service restart <downstream-service-id>

# Or rollback if recently deployed
narad service rollback <downstream-service-id> --version <previous-version>
```

**Resolution 3: Terminate blocking queries**

```sql
-- Find and terminate blocking query
SELECT pg_terminate_backend(<blocking-pid>);

-- Or cancel the query if termination is too aggressive
SELECT pg_cancel_backend(<blocking-pid>);
```

**Resolution 4: Scale connection pools**

```yaml
database:
  max_open_connections: 200
  max_idle_connections: 50
  connection_max_lifetime: 30m
```

**Resolution 5: Implement circuit breaker**

```yaml
# API Gateway config
circuit_breaker:
  enabled: true
  error_threshold: 50  # percentage
  min_requests: 10
  timeout: 30s
  half_open_requests: 3
```

### Prevention

- Set appropriate timeout values at every layer
- Implement circuit breakers for downstream dependencies
- Monitor connection pool utilization
- Set up alerts for pool exhaustion approaching
- Regular performance testing under load
- Implement request context propagation and deadline support
- Use connection pool metrics for anomaly detection

---

## 8. Memory Usage High

### Symptoms

- Prometheus alert `HighMemoryUsage` firing
- Container approaching or exceeding memory limit
- OOMKilled events in Kubernetes
- Pods restarting unexpectedly
- Performance degradation (swap or GC pressure)
- `kubectl top pods` showing usage greater than 80% of limit

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Memory leak in application code | High | Unbounded growth in heap usage |
| Large number of concurrent connections | High | Each connection consumes memory |
| Excessive caching | Medium | Cache not bounded or evicted |
| Large request/response payloads | Medium | Processing large objects in memory |
| Go routine leak (Go) | Medium | Goroutines accumulating without cleanup |
| Thread pool growth (Java) | Medium | Unbounded thread creation |
| Database result set too large | Low | Loading entire large table into memory |
| External library memory leak | Low | Bug in third-party dependency |

### Diagnostic Steps

**Step 1: Identify which component**

```bash
kubectl top pods -n narad-prod --sort-by=memory
# Identify pods with highest memory usage
```

**Step 2: Get heap profile (Go)**

```bash
kubectl port-forward -n narad-prod deploy/ncc-server 9091:9091
curl http://localhost:9091/debug/pprof/heap > heap.prof
go tool pprof -http=:8080 heap.prof
# Analyze: top allocations, inuse_space, inuse_objects
```

**Step 3: Get heap profile (Java)**

```bash
kubectl exec -n narad-prod deploy/ncc-server -- jcmd 1 GC.heap_dump /tmp/heap.hprof
kubectl cp narad-prod/<pod-name>:/tmp/heap.hprof ./heap.hprof
# Analyze with Eclipse MAT or IntelliJ Profiler
```

**Step 4: Check goroutine count (Go)**

```bash
curl http://localhost:9091/debug/pprof/goroutine?debug=1 | head -20
# Look for excessive goroutines with same stack trace (potential leak)
```

**Step 5: Check connection counts**

```bash
# gRPC connection count
curl -s http://ncc-primary.narad.svc:9091/metrics | grep "grpc_server_connections"

# Tunnel connection count
narad conn list --count
```

**Step 6: Check GC behavior**

```bash
# Go
curl -s http://localhost:9091/debug/pprof/ | grep -i gc

# Java
kubectl exec -n narad-prod deploy/ncc-server -- jstat -gc 1 1000 5
```

### Resolution

**Resolution 1: Increase memory limit (temporary)**

```bash
kubectl set resources deploy/ncc-server -n narad-prod \
  --limits=memory=4Gi \
  --requests=memory=2Gi
```

**Resolution 2: Restart the component**

```bash
kubectl rollout restart deploy/ncc-server -n narad-prod
```

**Resolution 3: Reduce connection limits**

```yaml
tunnel:
  max_connections_per_tunnel: 500  # Reduce from 1000

database:
  max_open_connections: 50  # Reduce from 100
```

**Resolution 4: Enable cache size limits**

```yaml
cache:
  jti_replay_cache:
    max_entries: 100000
    ttl: 16m
  rbac_cache:
    max_entries: 50000
    ttl: 5m
```

**Resolution 5: Apply memory leak fix (long-term)**

- Identify leaking objects from heap profile
- Fix in application code
- Deploy hotfix or new version
- Monitor memory usage after fix

### Prevention

- Memory profiling in CI pipeline for every release
- Benchmark memory usage under load before deployment
- Set resource limits and requests appropriately
- Configure bounded caches with eviction policies
- Monitor memory growth rate (not just absolute value)
- Alert on increasing memory trend (memory growing over time indicates leak)

---

## 9. CPU Usage High

### Symptoms

- Prometheus alert `HighCPUUsage` firing
- `kubectl top pods` showing CPU near limit
- Request throttling by Kubernetes
- Increased response latency
- Slow health check responses
- Agent heartbeats delayed

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| High request rate | High | Traffic spike beyond capacity |
| Heavy computation | Medium | Processing-intensive operations |
| Infinite loop or tight loop | Medium | Bug in application code |
| Excessive GC activity | Medium | GC consuming CPU cycles |
| Inefficient serialization | Medium | Protobuf/JSON marshal overhead |
| Cryptographic operations overload | Low | Too many TLS handshakes or sign operations |
| Logging at high verbosity | Low | Debug logging generating CPU load |

### Diagnostic Steps

**Step 1: Identify high-CPU component**

```bash
kubectl top pods -n narad-prod --sort-by=cpu
```

**Step 2: Get CPU profile (Go)**

```bash
curl http://localhost:9091/debug/pprof/profile?seconds=30 > cpu.prof
go tool pprof -http=:8080 cpu.prof
# Identify top CPU consumers
```

**Step 3: Get CPU profile (Java)**

```bash
kubectl exec -n narad-prod deploy/ncc-server -- jcmd 1 JFR.start duration=30s filename=/tmp/recording.jfr
kubectl cp narad-prod/<pod>:/tmp/recording.jfr ./recording.jfr
# Open with JDK Mission Control
```

**Step 4: Check request rates**

```bash
# API Gateway metrics
curl -s http://api-gateway.narad.svc:9091/metrics | grep "http_requests_total"

# gRPC request rate
curl -s http://ncc-primary.narad.svc:9091/metrics | grep "grpc_server_handled_total"
```

**Step 5: Check for hot loops**

```bash
# Goroutine dump
curl http://localhost:9091/debug/pprof/goroutine?debug=1 > goroutines.txt
# Look for goroutines with similar long stack traces
grep -c "goroutine" goroutines.txt
```

**Step 6: Check log levels**

```bash
narad config show | grep log_level
# Debug logging can be CPU-intensive
```

### Resolution

**Resolution 1: Scale horizontally**

```bash
kubectl scale deploy/ncc-server -n narad-prod --replicas=<current+2>
```

**Resolution 2: Increase CPU limit (temporary)**

```bash
kubectl set resources deploy/ncc-server -n narad-prod \
  --limits=cpu=4 \
  --requests=cpu=2
```

**Resolution 3: Reduce log level**

```yaml
log_level: warn  # Change from debug or info
```

**Resolution 4: Rate limit incoming requests**

```yaml
rate_limiting:
  default_rate: 50  # Reduce from 100
  default_burst: 100  # Reduce from 200
```

**Resolution 5: Optimize hot path**

- Identify CPU-intensive functions from profiles
- Optimize algorithms, reduce allocations
- Consider caching computed results
- Deploy optimized version

**Resolution 6: Enable gRPC keepalive enforcement**

```yaml
grpc:
  keepalive:
    max_connection_idle: 5m
    max_connection_age: 30m
    max_connection_age_grace: 5m
    time: 2m
    timeout: 20s
```

### Prevention

- CPU profiling in load test environment
- Auto-scaling based on CPU utilization (HPA)
- Capacity planning for peak load
- Rate limiting at multiple layers
- Regular performance benchmarking
- Alert on CPU trend (sustained increase)

---

## 10. Database Connection Pool Exhausted

### Symptoms

- Application logs show "connection pool exhausted" or "too many clients"
- New database connections failing with timeout
- `remaining connection slots are reserved` in PostgreSQL logs
- API returning 503 errors for database-dependent operations
- Existing connections working but new operations timing out
- `max_connections` limit reached in PostgreSQL

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Too many concurrent requests | High | Peak load exceeding capacity |
| Long-running queries holding connections | High | Slow query blocking other requests |
| Connection leak in application | Medium | Connections not returned to pool |
| Idle connections not released | Medium | `idle_in_transaction` sessions accumulating |
| Replica lag causing failover | Low | Primary failover redirecting all traffic |
| Pool configuration too low | Medium | Max connections set too low for workload |
| Connection timeout misconfiguration | Low | Timeout too long causing accumulation |

### Diagnostic Steps

**Step 1: Check database connections**

```sql
-- Total connections and by state
SELECT count(*), state FROM pg_stat_activity GROUP BY state;

-- Check max_connections setting
SHOW max_connections;

-- Check per-user connections
SELECT usename, count(*) FROM pg_stat_activity GROUP BY usename;

-- Check per-database connections
SELECT datname, count(*) FROM pg_stat_activity GROUP BY datname;
```

**Step 2: Find long-running queries**

```sql
SELECT pid, now() - pg_stat_activity.query_start AS duration, query, state, wait_event_type, wait_event
FROM pg_stat_activity
WHERE state != 'idle' AND query NOT LIKE '%pg_stat_activity%'
ORDER BY duration DESC
LIMIT 20;
```

**Step 3: Find idle-in-transaction connections**

```sql
SELECT pid, now() - state_change AS idle_duration, query, application_name, client_addr
FROM pg_stat_activity
WHERE state = 'idle in transaction'
ORDER BY idle_duration DESC;
```

**Step 4: Check connection pool metrics**

```bash
# Application-side connection pool metrics
curl -s http://ncc-primary.narad.svc:9091/metrics | grep "db.*pool\|connection"
# Look for: active_connections, idle_connections, wait_count, wait_duration
```

**Step 5: Check for connection leaks**

```bash
# Monitor connection count trend
watch -n 5 'kubectl exec -n narad-data deploy/postgres -- psql -U narad -d narad_prod -c "SELECT count(*) FROM pg_stat_activity;"'
# If count steadily increasing without decreasing, likely a leak
```

### Resolution

**Resolution 1: Terminate idle/stuck connections**

```sql
-- Terminate all idle-in-transaction connections older than 5 minutes
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE state = 'idle in transaction'
  AND now() - state_change > interval '5 minutes';

-- Terminate specific long-running query
SELECT pg_terminate_backend(<pid>);
```

**Resolution 2: Increase database max_connections**

```sql
ALTER SYSTEM SET max_connections = 300;
SELECT pg_reload_conf();
```

**Resolution 3: Increase application pool size**

```yaml
database:
  max_open_connections: 100  # Increase based on capacity
  max_idle_connections: 25
  connection_max_lifetime: 30m
```

**Resolution 4: Set statement/transaction timeouts**

```sql
-- On database level
ALTER DATABASE narad_prod SET statement_timeout = '30s';
ALTER DATABASE narad_prod SET idle_in_transaction_session_timeout = '60s';

-- On role level
ALTER ROLE narad_app SET statement_timeout = '30s';
```

**Resolution 5: Optimize slow queries**

```sql
-- Identify queries needing optimization
SELECT queryid, calls, mean_exec_time, total_exec_time, query
FROM pg_stat_statements
ORDER BY total_exec_time DESC
LIMIT 20;

-- Add missing indexes based on query plans
EXPLAIN ANALYZE <slow-query>;
```

**Resolution 6: Restart application to clear leaked connections**

```bash
kubectl rollout restart deploy/ncc-server -n narad-prod
# This closes all connections and establishes fresh pool
```

### Prevention

- Configure `idle_in_transaction_session_timeout` on PostgreSQL
- Set `statement_timeout` appropriate to workload
- Monitor connection pool metrics and alert on pool nearing exhaustion
- Implement connection pool health checks and auto-recovery
- Regular review of slow queries via pg_stat_statements
- Capacity planning for max_connections based on expected concurrency
- Use connection pooling proxy (PgBouncer) for high-connection scenarios
- Set connection_max_lifetime to recycle connections periodically

---

## 11. Agent Heartbeat Timeout

### Symptoms

- Agent status changes to "OFFLINE" or "UNHEALTHY"
- `ERR_AGENT_HEARTBEAT_TIMEOUT` in NCC logs
- Prometheus alert `AgentOffline` firing
- Services proxied by agent become unavailable
- Tunnels associated with agent enter "DISCONNECTED" state

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Agent process crashed | High | narad-agent process stopped |
| Network interruption | High | Connectivity between agent and NCC lost |
| Host resource exhaustion | Medium | CPU/Memory overload on agent host |
| NCC server overload | Medium | NCC unable to process heartbeats in time |
| Firewall rule change | Low | New firewall rule blocking traffic |
| SPIRE SVID expired without renewal | Low | Agent lost identity and can't reconnect |

### Diagnostic Steps

**Step 1: Check agent process status (on agent host)**

```bash
systemctl status narad-agent
ps aux | grep narad-agent
```

**Step 2: Check agent logs**

```bash
journalctl -u narad-agent -n 50 --no-pager
tail -50 /var/log/narad/agent.log
```

**Step 3: Check network from agent to NCC**

```bash
ping ncc.narad.io
nc -zv ncc.narad.io 9090
openssl s_client -connect ncc.narad.io:9090 -showcerts
```

**Step 4: Check NCC server status**

```bash
narad health
kubectl get pods -n narad-prod -l app=ncc-server
kubectl logs -n narad-prod deploy/ncc-server --tail=100 | grep "<agent-id>"
```

**Step 5: Check host resources (on agent host)**

```bash
top -bn1 | head -5
df -h /
free -m
```

### Resolution

**Resolution 1: Restart agent**

```bash
systemctl restart narad-agent
systemctl status narad-agent
```

**Resolution 2: Force agent reconnect from NCC**

```bash
narad agent reconnect ag-prod-001
```

**Resolution 3: Restart NCC server (if overloaded)**

```bash
kubectl rollout restart deploy/ncc-server -n narad-prod
```

**Resolution 4: Re-register agent**

```bash
narad agent deregister ag-prod-001 --force
narad agent token generate --agent-id ag-prod-001
# On agent host
narad agent register --bootstrap-token <token> --agent-id ag-prod-001
```

**Resolution 5: Fix network issue**

```bash
# Check with network team for firewall changes
# Verify routes and DNS resolution
```

### Prevention

- Configure agent as systemd service with auto-restart
- Set appropriate heartbeat intervals (30s) and timeouts (90s)
- Implement agent watchdog that restarts agent on failure
- Monitor agent health from NCC with automated recovery
- Use redundant NCC servers for heartbeat processing
- Alert on agent offline with severity based on agent importance

---

## 12. API Rate Limiting

### Symptoms

- API returns `429 Too Many Requests`
- `X-RateLimit-Remaining` header approaching 0
- `ERR_RATE_LIMIT_EXCEEDED` error code
- Operations failing temporarily then succeeding later
- Burst of 429 errors during peak load

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Legitimate traffic spike | High | More clients/requests than configured limit |
| Misconfigured client retry loop | Medium | Client retrying aggressively after failure |
| Single client sending too many requests | Medium | Needs higher per-client limit |
| Rate limit too restrictive | Medium | Default limits too low for workload |
| Distributed operation causing spikes | Low | Many services coordinating, creating burst |

### Diagnostic Steps

**Step 1: Check rate limit headers in response**

```bash
curl -v https://api.narad.io/v1/agents 2>&1 | grep -i "ratelimit"
# X-RateLimit-Limit: 100
# X-RateLimit-Remaining: 45
# X-RateLimit-Reset: 1626500000
```

**Step 2: Check rate limit metrics**

```bash
curl -s http://api-gateway.narad.svc:9091/metrics | grep "rate_limit"
# rate_limit_exceeded_total
# rate_limit_remaining
```

**Step 3: Identify the throttled client**

```bash
# Check API Gateway logs
kubectl logs -n narad-prod deploy/api-gateway | grep "429\|rate_limit"
# Identify source IP, user agent, API key, or user
```

**Step 4: Check current rate limit configuration**

```bash
narad config show | grep rate_limit
# Or via API
curl https://api.narad.io/v1/admin/rate-limits \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

### Resolution

**Resolution 1: Increase rate limit for specific client**

```bash
narad rate-limit set --user <user-id> --rate 500 --burst 1000
```

**Resolution 2: Increase global rate limit (temporary)**

```yaml
rate_limiting:
  default_rate: 500
  default_burst: 1000
```

**Resolution 3: Implement exponential backoff in client**

```python
import time
import random

def api_call_with_retry(url, max_retries=5):
    for attempt in range(max_retries):
        response = requests.get(url)
        if response.status_code == 429:
            wait = (2 ** attempt) + random.uniform(0, 1)
            time.sleep(wait)
            continue
        return response
    raise Exception("Max retries exceeded")
```

**Resolution 4: Use bulk endpoints**

```bash
# Instead of 100 individual GET /agents/{id}, use:
curl GET https://api.narad.io/v1/agents?ids=id1,id2,id3,...&batch=true
```

### Prevention

- Use token bucket algorithm for rate limiting
- Configure per-client custom rate limits for heavy consumers
- Implement rate limit headers consistently across all responses
- Document rate limits clearly in API documentation
- Prefer batch/bulk endpoints for high-volume operations
- Monitor rate limit near-exhaustion, not just exhaustion

---

## 13. Vault Unavailable

### Symptoms

- `ERR_VAULT_UNAVAILABLE` in application logs
- Secrets cannot be retrieved
- Dynamic database credentials expiring
- Certificate renewal failing
- New service startup failing (can't get initial secrets)
- Vault sidecar or agent logs showing connection errors

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Vault pod not running | High | Vault pod crashed or not scheduled |
| Vault sealed | Medium | Vault restarted and needs unsealing |
| Network connectivity to Vault | Medium | Service to Vault network path broken |
| Vault overloaded | Low | Too many concurrent requests |
| Vault storage backend issue | Low | Integrated storage (Raft) having issues |
| TLS certificate issue | Medium | mTLS certificate for Vault expired |

### Diagnostic Steps

**Step 1: Check Vault status**

```bash
kubectl get pods -n narad-system -l app=vault
kubectl logs -n narad-system deploy/vault --tail=50
vault status  # From any pod that can reach Vault
```

**Step 2: Check if Vault is sealed**

```bash
vault status | grep Sealed
# If "Sealed: true", Vault needs unsealing
```

**Step 3: Check connectivity from application to Vault**

```bash
kubectl exec -n narad-prod deploy/ncc-server -- \
  nc -zv vault.narad.svc 8200
kubectl exec -n narad-prod deploy/ncc-server -- \
  curl -k https://vault.narad.svc:8200/v1/sys/health
```

**Step 4: Check Vault agent/sidecar logs**

```bash
kubectl logs -n narad-prod deploy/ncc-server -c vault-agent --tail=50
```

**Step 5: Check Vault storage**

```bash
kubectl exec -n narad-system deploy/vault -- vault operator raft list-peers
```

### Resolution

**Resolution 1: Unseal Vault**

```bash
# If using auto-unseal (HSM/KMS), Vault should auto-unseal
# If manual unseal:
vault operator unseal <unseal-key-1>
vault operator unseal <unseal-key-2>
vault operator unseal <unseal-key-3>

# Verify
vault status | grep Sealed
```

**Resolution 2: Restart Vault**

```bash
kubectl rollout restart deploy/vault -n narad-system
# Wait for Vault to be ready
kubectl wait --for=condition=ready pod -l app=vault -n narad-system --timeout=60s
# Unseal if necessary
```

**Resolution 3: Fix TLS certificates**

```bash
# Check Vault TLS certificate expiry
openssl s_client -connect vault.narad.svc:8200 -showcerts 2>&1 | \
  openssl x509 -noout -dates

# If expired, renew via Vault PKI
vault write pki/issue/vault-server common_name="vault.narad.svc" ttl="2160h"
# Update Vault deployment with new cert
```

**Resolution 4: Restart application sidecar to refresh connection**

```bash
kubectl rollout restart deploy/ncc-server -n narad-prod
```

**Resolution 5: Resolve Raft issues**

```bash
# If Raft leader election is stuck
kubectl exec -n narad-system deploy/vault -- vault operator step-down
```

### Prevention

- Use Vault auto-unseal with cloud KMS/HSM
- Deploy Vault in HA mode (3+ nodes)
- Monitor Vault health and seal status
- Implement circuit breaker for Vault calls in applications
- Cache secrets locally with TTL less than Vault lease TTL
- Test Vault failure scenarios in disaster recovery drills
- Set up Vault backup automation

---

## 14. SPIRE Server Issues

### Symptoms

- Agents cannot obtain or renew SVIDs
- `Failed to get SVID` in SPIRE agent logs
- New agent registration failing
- `ERR_CERT_EXPIRED` cascading across system
- SPIRE Server API returning errors
- Trust bundle not updating

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| SPIRE Server pod not running | High | Pod crashed or deleted |
| SPIRE Server datastore issue | Medium | SQLite datastore corrupted or locked |
| SPIRE Server overloaded | Medium | Too many agents requesting simultaneous SVIDs |
| SPIRE CA certificate expired | Low | SPIRE's own CA cert expired |
| Registration entries deleted | Low | Agent's SPIRE entry removed accidentally |

### Diagnostic Steps

**Step 1: Check SPIRE Server status**

```bash
kubectl get pods -n narad-system -l app=spire-server
kubectl logs -n narad-system deploy/spire-server --tail=100
```

**Step 2: Check SPIRE Server health**

```bash
kubectl exec -n narad-system deploy/spire-server -- \
  spire-server healthcheck
```

**Step 3: Check agent registration entries**

```bash
kubectl exec -n narad-system deploy/spire-server -- \
  spire-server entry count

# Check specific agent
kubectl exec -n narad-system deploy/spire-server -- \
  spire-server entry show -spiffeID spiffe://narad.io/agent/ag-prod-001
```

**Step 4: Check SPIRE agent connectivity**

```bash
# On agent host
spire-agent healthcheck -socketPath /run/spire/agent.sock
```

### Resolution

**Resolution 1: Restart SPIRE Server**

```bash
kubectl rollout restart deploy/spire-server -n narad-system
```

**Resolution 2: Recreate agent registration entry**

```bash
kubectl exec -n narad-system deploy/spire-server -- \
  spire-server entry create \
    -spiffeID spiffe://narad.io/agent/ag-prod-001 \
    -parentID spiffe://narad.io/spire/agent/join_token/<token-id> \
    -selector unix:uid:1000 \
    -ttl 3600
```

**Resolution 3: Rotate SPIRE CA if expired**

```bash
# Backup current state first
kubectl exec -n narad-system deploy/spire-server -- \
  spire-server bundle show > bundle-backup.pem

# Rotate CA (SPIRE will distribute via federation)
# This requires new root CA from ceremony
```

### Prevention

- Deploy SPIRE Server in HA mode
- Regular backup of SPIRE datastore
- Monitor SPIRE Server health metrics
- Alert on SVID issuance failures
- Test SPIRE recovery in disaster recovery drills

---

## 15. Kafka Consumer Lag

### Symptoms

- Audit events delayed in appearing in SIEM
- Market data feeds arriving late (Algo IQ)
- `kafka_consumer_lag` metric increasing
- Event processing delays
- Consumer group status showing LAG greater than threshold

### Causes

| Cause | Likelihood | Context |
|-------|-----------|---------|
| Consumer processing slower than production | High | Event handlers too slow |
| Consumer instance crashed | Medium | Fewer consumers sharing partition load |
| Network issues | Medium | Consumer cannot fetch from broker |
| Broker disk full | Low | Broker cannot accept new messages |
| Partition imbalance | Medium | Uneven distribution across consumers |

### Diagnostic Steps

**Step 1: Check consumer group lag**

```bash
kubectl exec -n narad-data deploy/kafka -- \
  kafka-consumer-groups --bootstrap-server localhost:9092 \
    --group audit-consumer --describe

# Look for LAG column
```

**Step 2: Check consumer status**

```bash
kubectl get pods -n narad-prod -l app=audit-consumer
kubectl logs -n narad-prod deploy/audit-consumer --tail=50
```

**Step 3: Check broker health**

```bash
kubectl get pods -n narad-data -l app=kafka
kubectl logs -n narad-data deploy/kafka --tail=50
kubectl exec -n narad-data deploy/kafka -- df -h /var/lib/kafka/data
```

### Resolution

**Resolution 1: Scale consumers**

```bash
kubectl scale deploy/audit-consumer -n narad-prod --replicas=5
# Note: Cannot scale beyond partition count
```

**Resolution 2: Increase partitions (requires rebalancing)**

```bash
kubectl exec -n narad-data deploy/kafka -- \
  kafka-topics --bootstrap-server localhost:9092 \
    --alter --topic audit-events --partitions 10
```

**Resolution 3: Restart slow consumer**

```bash
kubectl rollout restart deploy/audit-consumer -n narad-prod
```

**Resolution 4: Optimize consumer processing**

- Profile consumer code for bottlenecks
- Batch process events where possible
- Offload heavy processing to separate workers

### Prevention

- Monitor consumer lag with Prometheus + Alertmanager
- Configure appropriate partition count from start
- Ensure consumer processing scales linearly
- Set up consumer auto-scaling based on lag
- Regular performance testing of consumer pipeline

---

## Appendix: Diagnostic Quick Reference

### Top 10 Diagnostic Commands

| # | Command | What It Shows |
|---|---------|---------------|
| 1 | `narad agent health <id>` | Agent connectivity and health |
| 2 | `narad tunnel metrics <id>` | Tunnel performance and latency |
| 3 | `kubectl top pods -n narad-prod` | Resource usage by pod |
| 4 | `kubectl logs -n narad-prod deploy/<svc> --tail=100` | Recent application logs |
| 5 | `SELECT count(*), state FROM pg_stat_activity GROUP BY state;` | Database connections |
| 6 | `curl http://localhost:9091/debug/pprof/goroutine?debug=1` | Go goroutine dump |
| 7 | `openssl x509 -in cert.crt -noout -dates` | Certificate expiry |
| 8 | `vault status` | Vault health and seal status |
| 9 | `narad audit search --from=1h` | Recent audit events |
| 10 | `narad status` | Overall system status |

---

**Document Maintainer:** Operations Team
**Review Cycle:** Updated with each new issue discovered
**Next Review:** October 2026
