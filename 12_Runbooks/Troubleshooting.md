# Narad Troubleshooting Guide

## Table of Contents

| Issue | Section |
|---|---|
| Agent Won't Connect to NCC | [Read](#1-agent-wont-connect-to-ncc) |
| High Latency on Tunnels | [Read](#2-high-latency-on-tunnels) |
| Certificate Errors | [Read](#3-certificate-errors) |
| Authentication Failures | [Read](#4-authentication-failures) |
| Memory Leaks | [Read](#5-memory-leaks) |
| High CPU Usage | [Read](#6-high-cpu-usage) |
| Connection Drops | [Read](#7-connection-drops) |
| Service Discovery Failures | [Read](#8-service-discovery-failures) |
| Database Connection Issues | [Read](#9-database-connection-issues) |

---

## 1. Agent Won't Connect to NCC

### Symptoms

- Agent status shows **Offline** in NCC dashboard for >2 minutes
- Agent logs contain connection errors
- `systemctl status narad-agent` shows repeated restart cycles
- Heartbeat not received in NCC

### Diagnostic Commands

```bash
# Agent side — check connectivity to NCC
sudo narad-agent test-connection

# Check agent logs for error details
sudo journalctl -u narad-agent --since "10 min ago" --no-pager | grep -iE "error|fail|timeout|refused"

# Test basic network reachability
ping -c 4 ncc.company.com

# Test port connectivity
nc -zv ncc.company.com 8443
# or
openssl s_client -connect ncc.company.com:8443 -servername ncc.company.com

# Check DNS resolution
nslookup ncc.company.com
dig ncc.company.com

# Verify agent config
sudo narad-agent config validate --config /etc/narad/agent.yaml

# Check time synchronization (critical for TLS and token validation)
chronyc tracking
# or
timedatectl status

# NCC side — check agent-specific logs
sudo journalctl -u narad-ncc --since "10 min ago" | grep -i "<agent-name>"
```

### Resolution Steps

1. **Verify Token Validity**
   - Tokens expire if not used within 24 hours
   - Generate a new token from NCC UI and update agent config
   ```bash
   sudo narad-agent config set ncc.token "<new-token>"
   sudo systemctl restart narad-agent
   ```

2. **Check Time Synchronization**
   - Agent and NCC clocks must be within 30 seconds
   ```bash
   sudo chronyc -a makestep
   # or
   sudo ntpdate -u ncc.company.com
   ```

3. **Verify Firewall Rules**
   ```bash
   # NCC side
   sudo ufw status verbose | grep 8443
   sudo firewall-cmd --list-ports
   
   # Agent side — ensure outbound 8443 is allowed
   sudo iptables -L OUTPUT -n | grep 8443

   # AWS Security Group: verify outbound rule to NCC on 8443
   # Azure NSG: verify outbound rule to NCC on 8443
   # GCP Firewall: verify egress rule to NCC on 8443
   ```

4. **TLS/Certificate Issues**
   ```bash
   # Verify certificate chain from agent
   openssl s_client -connect ncc.company.com:8443 -showcerts 2>&1 | grep -E "Verify return code|subject|issuer"
   
   # If self-signed or internal CA, add to agent trust store
   sudo cp company-ca.crt /usr/local/share/ca-certificates/
   sudo update-ca-certificates
   ```

5. **Agent ID Conflict**
   ```bash
   # If agent was cloned from a VM template, clear the persisted ID
   sudo systemctl stop narad-agent
   sudo rm /var/lib/narad-agent/agent-id
   sudo systemctl start narad-agent
   ```

6. **Network Proxy Interference**
   ```bash
   # If behind an HTTP proxy, configure the agent
   sudo narad-agent config set proxy.url "http://proxy.company.com:8080"
   sudo systemctl restart narad-agent
   ```

---

## 2. High Latency on Tunnels

### Symptoms

- Users report slow responses on applications tunneled through Narad
- Ping times through tunnel exceed 100ms (when direct is <10ms)
- NCC dashboard shows latency spike on connections
- `narad-ncc connection stats` shows elevated p50/p99

### Diagnostic Commands

```bash
# Measure latency through the tunnel
narad-ncc connection latency --connection-id <id> --count 10

# Compare with direct latency
ping -c 10 <target-ip>

# Check tunnel stats
narad-ncc connection stats --id <id> --format json | jq '.'

# Check agent resource utilization on both source and target
ssh <source-agent> "top -bn1 | head -5"
ssh <target-agent> "top -bn1 | head -5"

# Check NCC resource utilization
sudo htop -p $(pgrep -f narad-ncc)

# Check for packet loss on tunnel
narad-ncc tunnel stats --connection-id <id> | grep -E "packet_loss|retransmit"

# Trace route through tunnel
narad-ncc connection traceroute --id <id>
```

### Resolution Steps

1. **Increase Tunnel Buffer Size**
   ```yaml
   # On both source and target agent configs:
   tunnels:
     buffer_size: 131072    # Double from default 65536
     max_concurrent: 100    # Increase if saturation observed
   ```

2. **Enable Compression for High-Latency Links**
   ```bash
   narad-ncc connection configure --id <id> --compression zstd --compression-level 3
   ```

3. **Check for Intermediate Network Hops**
   - If source and target are in different regions, latency is expected
   - Consider deploying a relay agent in a colocated data center:
   ```bash
   narad-ncc relay create --source-region us-east-1 --target-region ap-south-1 --relay-agent relay-gateway-01
   ```

4. **NCC Resource Saturation**
   ```bash
   # Check if NCC is CPU-bound
   sudo mpstat 1 5

   # If CPU >80%, scale:
   # - Add more vCPUs
   # - If HA, add a node to the cluster
   # - Enable connection offloading
   sudo narad-ncc config set performance.connection_offloading true
   sudo systemctl restart narad-ncc
   ```

5. **TCP Tuning on Agent Hosts**
   ```bash
   # Apply kernel tuning
   sudo tee -a /etc/sysctl.d/99-narad.conf <<EOF
   net.core.rmem_max = 134217728
   net.core.wmem_max = 134217728
   net.ipv4.tcp_rmem = 4096 87380 134217728
   net.ipv4.tcp_wmem = 4096 65536 134217728
   net.ipv4.tcp_congestion_control = bbr
   EOF
   sudo sysctl --system
   ```

6. **Split Large Connections**
   ```bash
   # For database connections, use connection pooling
   narad-ncc connection configure --id <id> --pooling true --pool-size 10
   ```

---

## 3. Certificate Errors

### Symptoms

- Agent logs: `x509: certificate signed by unknown authority`
- Agent logs: `x509: certificate has expired or is not yet valid`
- Browser shows certificate warning when accessing NCC UI
- Agent registration fails with TLS handshake error

### Diagnostic Commands

```bash
# Check certificate details
openssl s_client -connect ncc.company.com:443 -servername ncc.company.com </dev/null 2>/dev/null | \
  openssl x509 -noout -dates -subject -issuer -san

# Check certificate expiry
openssl s_client -connect ncc.company.com:443 -servername ncc.company.com </dev/null 2>/dev/null | \
  openssl x509 -noout -enddate

# Check certificate chain
openssl s_client -connect ncc.company.com:443 -showcerts </dev/null 2>/dev/null | \
  grep -E "s:|i:|Verify return code"

# Validate certificate file
sudo openssl x509 -in /etc/narad/certs/fullchain.pem -noout -text | head -20

# Check private key matches certificate
sudo openssl x509 -noout -modulus -in /etc/narad/certs/fullchain.pem | openssl md5
sudo openssl rsa -noout -modulus -in /etc/narad/certs/privkey.pem | openssl md5
# Both MD5 hashes must match

# Check NCC TLS configuration
sudo narad-ncc config get server.tls_cert
sudo narad-ncc config get server.tls_key
```

### Resolution Steps

1. **Certificate Expired**
   ```bash
   # Renew certificate
   sudo certbot renew --cert-name ncc.company.com
   # Or with custom CA
   # Obtain new certificate, then:
   sudo cp /path/to/new/fullchain.pem /etc/narad/certs/fullchain.pem
   sudo cp /path/to/new/privkey.pem /etc/narad/certs/privkey.pem
   sudo chmod 600 /etc/narad/certs/privkey.pem
   sudo systemctl reload narad-ncc
   ```

2. **Self-Signed / Internal CA Not Trusted by Agents**
   ```bash
   # On each agent, add the CA certificate to the system trust store
   # Linux:
   sudo cp company-ca.crt /usr/local/share/ca-certificates/company-ca.crt
   sudo update-ca-certificates
   
   # Or configure the agent to trust a specific CA:
   sudo narad-agent config set ncc.tls_ca_cert /etc/narad/certs/company-ca.crt
   sudo systemctl restart narad-agent

   # Windows:
   Import-Certificate -FilePath "C:\certs\company-ca.crt" -CertStoreLocation "Cert:\LocalMachine\Root"
   Restart-Service NaradAgent
   ```

3. **Certificate CN/SAN Mismatch**
   ```bash
   # Check what hostname the agent is connecting to
   grep "ncc.host" /etc/narad/agent.yaml
   
   # Verify the certificate covers that hostname
   openssl s_client -connect ncc.company.com:8443 -servername ncc.company.com </dev/null 2>/dev/null | \
     openssl x509 -noout -text | grep -A1 "Subject Alternative Name"
   
   # If mismatched, either:
   # A: Update DNS so hostname matches cert
   # B: Get a new certificate covering the correct hostname
   # C: Update agent config to use a hostname the cert covers
   ```

4. **Intermediate Certificate Missing**
   ```bash
   # Ensure fullchain.pem contains the complete chain:
   # 1. Server certificate
   # 2. Intermediate CA certificate(s)
   # 3. Root CA certificate (optional, but recommended)
   
   cat /etc/narad/certs/fullchain.pem
   # Should show at least 2 certificate blocks
   
   # Rebuild fullchain if needed:
   cat server.crt intermediate.crt root.crt > /etc/narad/certs/fullchain.pem
   sudo systemctl reload narad-ncc
   ```

---

## 4. Authentication Failures

### Symptoms

- NCC UI login returns "Invalid credentials" despite correct password
- API requests return `401 Unauthorized`
- Agent registration fails with `authentication failed`
- LDAP/SAML users unable to log in
- Repeated account lockouts

### Diagnostic Commands

```bash
# Check NCC auth logs
sudo journalctl -u narad-ncc --since "10 min ago" | grep -iE "auth|login|token"

# Test local authentication
narad-ncc auth test-local --username admin --password "test-password"

# Test LDAP connectivity
narad-ncc auth test-ldap

# Test SAML metadata
narad-ncc auth test-saml

# Check user account status
narad-ncc user get --username admin | grep -E "locked|enabled|failed_attempts"

# Check JWT signing key
sudo narad-ncc config get auth.jwt_secret | head -c 20

# View recent login attempts
narad-ncc audit log --filter "action:login" --since 1h
```

### Resolution Steps

1. **Account Locked**
   ```bash
   # Unlock user account
   narad-ncc user unlock --username admin
   
   # Check lockout policy
   narad-ncc config get auth.lockout_policy
   # max_attempts: 5
   # lockout_duration: 900  (15 minutes)
   ```

2. **JWT Token Expired**
   ```bash
   # Check token expiry
   curl -sk -H "Authorization: Bearer <token>" https://ncc.company.com/api/v1/auth/check
   
   # Increase session timeout if needed
   sudo narad-ncc config set auth.session_timeout 7200
   sudo systemctl reload narad-ncc
   ```

3. **LDAP/SAML Configuration Issues**
   ```bash
   # Re-verify LDAP bind
   ldapsearch -x -H ldap://ldap.company.com:389 \
     -D "cn=readonly,dc=company,dc=com" -w "<password>" \
     -b "dc=company,dc=com" "(uid=admin)"
   
   # Re-configure LDAP in NCC
   narad-ncc auth ldap configure --server ldap.company.com:389 --base-dn "dc=company,dc=com" \
     --bind-dn "cn=readonly,dc=company,dc=com" --bind-password "<password>" \
     --user-filter "(uid={{username}})"
   
   # For SAML, verify IdP metadata URL is accessible
   curl -I https://idp.company.com/metadata
   ```

4. **Agent Token Issues**
   ```bash
   # Token is single-use — if already consumed, generate new token
   # From NCC UI: Agents → Generate Token → Copy → Update agent config
   
   # Token must be used within 24 hours of generation
   # Check token creation time from audit logs
   narad-ncc audit log --filter "action:token.created" --since 24h
   ```

5. **Password Hashing Migration**
   ```bash
   # After upgrade, old password hashes are auto-upgraded on login
   # If a user cannot log in after upgrade, reset their password
   narad-ncc user reset-password --username admin --temp-password "TempPass123!"
   # User must change on next login
   ```

6. **MFA Failure**
   ```bash
   # Reset MFA for a user
   narad-ncc user mfa reset --username admin
   
   # Disable MFA enforcement temporarily
   sudo narad-ncc config set auth.mfa_enabled false
   sudo systemctl reload narad-ncc
   ```

---

## 5. Memory Leaks

### Symptoms

- NCC or Agent memory usage grows continuously over hours/days
- OOM killer terminates the process
- System swap usage increases
- REST API response times degrade over time

### Diagnostic Commands

```bash
# Check memory usage over time
watch -n 30 'ps -eo pid,user,rss,comm | grep narad'

# Get detailed memory profile
narad-ncc debug pprof heap --output /tmp/heap-profile.pb.gz
narad-ncc debug pprof allocs --output /tmp/allocs-profile.pb.gz

# Analyze with Go tools
go tool pprof -http=:8080 /tmp/heap-profile.pb.gz

# Check goroutine count (rising goroutines = leak)
narad-ncc debug pprof goroutine --output /tmp/goroutine-profile.pb.gz
curl -sk https://localhost/debug/pprof/goroutine?debug=1 | head -50

# Check for connection leaks
sudo ss -tnp | grep narad-ncc | wc -l
narad-ncc debug connection-count

# Check agent memory
narad-ncc agent stats --agent prod-web-01 | grep memory
```

### Resolution Steps

1. **Restart Affected Process**
   ```bash
   # Short-term fix
   sudo systemctl restart narad-ncc
   # Or for agent:
   narad-ncc agent restart --agent prod-web-01
   ```

2. **Configure Service Memory Limits**
   ```bash
   # NCC systemd override
   sudo systemctl edit narad-ncc
   # Add:
   [Service]
   MemoryMax=4G
   MemoryHigh=3G
   
   sudo systemctl daemon-reload
   sudo systemctl restart narad-ncc
   ```

3. **Reduce Connection Pool Sizes**
   ```yaml
   database:
     max_connections: 50    # Reduce from 100
     max_idle_connections: 10
   
   redis:
     pool_size: 20          # Reduce from 50
   ```

4. **Enable Periodic Soft Restart**
   ```bash
   # Schedule a daily soft restart during low-traffic hours
   echo "0 3 * * * root systemctl reload narad-ncc" | sudo tee /etc/cron.d/narad-restart
   ```

5. **Capture Memory Profile for Engineering**
   ```bash
   # Before restarting, capture profiles to submit with bug report
   narad-ncc debug profile collect --output /tmp/ncc-profile-$(date +%s).tar.gz
   # Collects: heap profile, goroutines, CPU profile, thread create profile, allocs
   # Submit this to Narad support
   ```

6. **Check Agent Tuneables**
   ```bash
   # Reduce tunnel buffer if many idle connections
   sudo narad-agent config set tunnels.buffer_size 32768
   sudo narad-agent config set tunnels.idle_timeout 120
   sudo systemctl restart narad-agent
   ```

---

## 6. High CPU Usage

### Symptoms

- `top` shows narad-ncc or narad-agent using >80% CPU sustained
- API latency increases
- Tunnel throughput decreases
- System load average exceeds CPU count

### Diagnostic Commands

```bash
# Identify CPU-consuming threads
top -H -p $(pgrep -f narad-ncc)

# CPU profile (30-second sample)
narad-ncc debug pprof cpu --duration 30s --output /tmp/cpu-profile.pb.gz

# Analyze
go tool pprof -http=:8080 /tmp/cpu-profile.pb.gz

# Check tunnel count vs capacity
narad-ncc tunnel count
narad-ncc config get tunnels.max_concurrent

# Check API request rate
curl -sk https://localhost/debug/metrics | grep "api_requests_total"

# Check for tight loops in logs
sudo journalctl -u narad-ncc --since "5 min ago" | grep -c "WARN\|ERROR"
# High rate indicates retry storms
```

### Resolution Steps

1. **Identify and Restart Rogue Connections**
   ```bash
   # List high-traffic connections
   narad-ncc connection list --sort-by throughput --limit 10
   
   # Restart a problematic connection
   narad-ncc connection restart --id <id>
   ```

2. **Scale Resources**
   ```bash
   # Vertically: add more vCPUs to the NCC instance
   # Horizontally: add a node to the HA cluster
   narad-ncc cluster add-node --host ncc4.internal --role worker
   ```

3. **Enable Rate Limiting**
   ```yaml
   # In ncc.yaml
   rate_limiting:
     enabled: true
     api_requests_per_second: 1000
     agent_connections_per_second: 50
     tunnels_per_agent: 100
   ```

4. **Disable Unused Features**
   ```bash
   sudo narad-ncc config set features.prometheus_metrics false
   sudo narad-ncc config set features.audit_log_verbose false
   sudo narad-ncc config set features.topology_auto_discovery false
   sudo systemctl reload narad-ncc
   ```

5. **Check for Antivirus Interference (Windows Agent)**
   ```powershell
   # Exclude Narad directories from real-time scanning
   Add-MpPreference -ExclusionPath "C:\Program Files\Narad\Agent"
   Add-MpPreference -ExclusionPath "C:\ProgramData\Narad\Agent"
   Add-MpPreference -ExclusionProcess "narad-agent.exe"
   ```

6. **Go Runtime Tuning**
   ```bash
   # Increase GC percentage (reduces GC frequency at cost of memory)
   sudo narad-ncc config set performance.go_gc_percent 200
   # Or set via environment
   # Environment=GOGC=200 in systemd unit file
   ```

---

## 7. Connection Drops

### Symptoms

- Established tunnels disconnect unexpectedly
- NCC UI shows connection status cycling between Connected/Disconnected
- Agent reconnection events logged frequently
- Users report intermittent connectivity through tunnels

### Diagnostic Commands

```bash
# Check agent reconnection log
sudo journalctl -u narad-agent --since "1 hour ago" | grep -c "reconnect\|disconnect"

# Check NCC-side reconnection events
sudo journalctl -u narad-ncc --since "1 hour ago" | grep -i "agent.*disconnect"

# Check network stability between agent and NCC
mtr -r -c 100 ncc.company.com

# Check agent heartbeat success rate
narad-ncc agent heartbeat-history --agent prod-web-01 --since 1h

# Check system resource pressure at time of drops
sudo journalctl -u narad-agent -S "$(date -d '1 hour ago' +%Y-%m-%d\ %H:%M)" | \
  grep -i "oom\|memory\|timeout"

# Check firewall connection tracking table
sudo conntrack -S
# If max reached, connections get dropped
```

### Resolution Steps

1. **Increase Heartbeat Tolerance**
   ```yaml
   # On agent:
   ncc:
     heartbeat_interval: 15s
     reconnect_interval: 3s
     max_missed_heartbeats: 5   # Up from default 3
   
   # On NCC:
   agent:
     heartbeat_timeout: 90s      # Up from default 45s
   ```

2. **Reduce Firewall Connection Tracking Timeout**
   ```bash
   # If stateful firewall is dropping idle connections
   # Tune agent to send keepalives more frequently than firewall timeout
   sudo narad-agent config set ncc.keepalive_interval 60s
   ```

3. **Increase System Connection Limits**
   ```bash
   # Linux
   sudo tee -a /etc/sysctl.d/99-narad.conf <<EOF
   net.core.somaxconn = 65535
   net.ipv4.tcp_max_syn_backlog = 8192
   net.ipv4.ip_local_port_range = 1024 65535
   net.ipv4.tcp_tw_reuse = 1
   net.ipv4.tcp_fin_timeout = 15
   EOF
   sudo sysctl --system
   
   # Increase file descriptor limits
   sudo tee -a /etc/security/limits.d/narad.conf <<EOF
   narad soft nofile 65536
   narad hard nofile 65536
   EOF
   ```

4. **Check for Load Balancer Timeouts**
   ```bash
   # If NCC is behind a load balancer, ensure idle timeout > agent reconnect
   # AWS NLB: idle_timeout = 350s (max)
   # HAProxy: timeout tunnel = 1h
   # Nginx: proxy_read_timeout = 3600s
   ```

5. **Enable TCP Keepalives on Agent**
   ```yaml
   ncc:
     tcp_keepalive: true
     tcp_keepalive_idle: 60s
     tcp_keepalive_interval: 10s
     tcp_keepalive_count: 6
   ```

6. **Isolate Faulty Network Path**
   ```bash
   # If certain agents in same subnet drop together, investigate network path
   # Deploy a relay agent on a different network segment
   narad-ncc relay create --agent prod-web-01 --via relay-gateway-01
   ```

---

## 8. Service Discovery Failures

### Symptoms

- Agents not automatically discovering services
- Service catalog shows stale/incorrect entries
- New services not appearing in NCC
- Service Discovery logs show errors

### Diagnostic Commands

```bash
# Check service discovery status
narad-ncc service-discovery status

# List discovered services
narad-ncc service-discovery services --agent prod-web-01

# Check discovery rules
narad-ncc service-discovery rules list

# Test a specific discovery rule
narad-ncc service-discovery test --rule-id <id> --agent prod-web-01

# Check agent-side discovery logs
sudo journalctl -u narad-agent | grep -i "discovery"

# Manually trigger discovery
narad-ncc service-discovery trigger --agent prod-web-01

# Check if nominated ports are actually listening on the agent
ssh prod-web-01 "sudo ss -tlnp"
```

### Resolution Steps

1. **Verify Discovery Rule Configuration**
   ```yaml
   service_discovery:
     enabled: true
     scan_interval: 60s
     rules:
       - name: "TCP listeners"
         type: port_scan
         ports: "1-65535"
         exclude_ports: "22,25,53,123"
       - name: "Docker containers"
         type: docker
         include_labels:
           - "narad.enable=true"
       - name: "Kubernetes services"
         type: kubernetes
         namespace: "*"
       - name: "Systemd services"
         type: systemd
         filter: "nginx|postgresql|redis|mysql"
   ```

2. **Agent Permissions**
   ```bash
   # Docker discovery requires agent in docker group
   sudo usermod -aG docker narad-agent
   sudo systemctl restart narad-agent
   
   # Kubernetes discovery requires service account with list/get permissions
   # Process discovery requires appropriate /proc access
   ```

3. **Port Scan Range Too Large**
   ```bash
   # Full port scan (1-65535) can take minutes; reduce scope
   narad-ncc service-discovery rule update --name "TCP listeners" \
     --ports "80,443,3000,3306,5432,6379,8080,8443,9090,27017"
   ```

4. **Stale Service Cleanup**
   ```bash
   # Manually cleanup stale entries
   narad-ncc service-discovery cleanup --older-than 1h
   
   # Configure automatic cleanup
   sudo narad-ncc config set service_discovery.stale_timeout 3600
   ```

5. **DNS-Based Discovery Issues**
   ```bash
   # If using SRV record discovery
   dig _narad._tcp.company.com SRV
   
   # Verify agent can resolve DNS
   ssh prod-web-01 "nslookup db-master.internal"
   ```

---

## 9. Database Connection Issues

### Symptoms

- NCC logs: `pq: connection refused`, `dial tcp: connect: connection refused`
- NCC Web UI shows "Database Error" or 500 errors
- `narad-ncc db ping` fails
- API responses slow or timeout
- Connection pool exhausted messages in logs

### Diagnostic Commands

```bash
# Test database connectivity from NCC
narad-ncc db ping

# Check direct PostgreSQL connection
PGPASSWORD="$DB_PASS" psql -h localhost -U narad -d narad_ncc -c "SELECT 1;"

# Check database connection pool status
narad-ncc db pool-status

# Check PostgreSQL status
sudo systemctl status postgresql

# Check PostgreSQL logs
sudo tail -100 /var/log/postgresql/postgresql-15-main.log

# Check active connections
PGPASSWORD="$DB_PASS" psql -h localhost -U narad -d narad_ncc -c \
  "SELECT count(*) as total, state FROM pg_stat_activity GROUP BY state;"

# Check for long-running queries
PGPASSWORD="$DB_PASS" psql -h localhost -U narad -d narad_ncc -c \
  "SELECT pid, now() - pg_stat_activity.query_start AS duration, query, state
   FROM pg_stat_activity
   WHERE state != 'idle' AND now() - pg_stat_activity.query_start > interval '5 seconds'
   ORDER BY duration DESC;"

# Check disk space
df -h /var/lib/postgresql
```

### Resolution Steps

1. **PostgreSQL Service Down**
   ```bash
   sudo systemctl status postgresql
   sudo systemctl start postgresql
   
   # If won't start, check logs
   sudo journalctl -u postgresql --since "5 min ago" --no-pager
   ```

2. **Connection Pool Exhausted**
   ```bash
   # Increase max connections in NCC
   sudo narad-ncc config set database.max_connections 200
   sudo systemctl restart narad-ncc
   
   # On PostgreSQL side, ensure max_connections accommodates NCC
   # Edit postgresql.conf:
   # max_connections = 250
   # shared_buffers = 512MB
   sudo systemctl reload postgresql
   ```

3. **Idle-in-Transaction Connections**
   ```bash
   # Kill idle transactions older than 5 minutes
   PGPASSWORD="$DB_PASS" psql -h localhost -U narad -d narad_ncc -c \
     "SELECT pg_terminate_backend(pid)
      FROM pg_stat_activity
      WHERE state = 'idle in transaction'
      AND now() - state_change > interval '5 minutes';"
   
   # Prevent by setting idle_in_transaction_session_timeout
   PGPASSWORD="$DB_PASS" psql -h localhost -U narad -d narad_ncc -c \
     "ALTER DATABASE narad_ncc SET idle_in_transaction_session_timeout = '300s';"
   ```

4. **SSL/TLS Connection Issues**
   ```yaml
   # If NCC cannot connect with SSL, try without (insecure — dev only):
   database:
     ssl_mode: disable
   
   # For proper SSL:
   database:
     ssl_mode: require
     ssl_ca_cert: /etc/narad/certs/db-ca.pem
     ssl_cert: /etc/narad/certs/db-client.pem
     ssl_key: /etc/narad/certs/db-client-key.pem
   ```

5. **Database Disk Full**
   ```bash
   # Check WAL size
   du -sh /var/lib/postgresql/15/main/pg_wal/
   
   # Clean up old WAL files if replication is not configured
   # WARNING: Only if you're not using replication
   PGPASSWORD="$DB_PASS" psql -h localhost -U narad -d narad_ncc -c "CHECKPOINT;"
   
   # Vacuum and analyze
   PGPASSWORD="$DB_PASS" vacuumdb -h localhost -U narad -d narad_ncc --analyze --jobs=4
   
   # Clean up old audit logs in the database
   narad-ncc audit purge --older-than 90d
   ```

6. **Network Latency to Database**
   ```bash
   # If database is remote, check latency
   ping -c 10 db.internal
   
   # Consider moving database to same host/rack as NCC
   # Or enable connection pooling with PgBouncer
   ```

---

## General Diagnostic Reference

### Useful Log Locations

| Component | Log Location |
|---|---|
| NCC (systemd) | `journalctl -u narad-ncc` |
| NCC (file) | `/var/log/narad/ncc.log` |
| Agent — Linux (systemd) | `journalctl -u narad-agent` |
| Agent — Linux (file) | `/var/log/narad/agent.log` |
| Agent — Windows | `C:\ProgramData\Narad\Agent\logs\agent.log` |
| Agent — Windows (Event Log) | Event Viewer → Application → Source: NaradAgent |
| PostgreSQL | `/var/log/postgresql/postgresql-*.log` |
| Redis | `/var/log/redis/redis-server.log` |
| Audit Logs (DB) | Table: `ncc.audit_log` |

### Log Level Adjustment

```bash
# Increase verbosity for troubleshooting
sudo narad-ncc config set logging.level debug
sudo systemctl reload narad-ncc

# Remember to revert after investigation
sudo narad-ncc config set logging.level info
sudo systemctl reload narad-ncc
```

### Comprehensive Diagnostic Bundle

```bash
# Generate a diagnostic bundle for support
narad-ncc diagnostics collect --output /tmp/narad-diagnostics-$(date +%Y%m%d-%H%M%S).tar.gz

# The bundle includes (sanitized):
# - NCC configuration (passwords redacted)
# - Recent NCC logs
# - Database connection diagnostics
# - Agent status summary
# - System resource snapshot
# - Network connectivity tests
# - Version information
# - Go runtime stats
```

---

## Related Documentation

- [Installation Guide](InstallationGuide.md)
- [Upgrade Guide](UpgradeGuide.md)
- [RCA Process](RCAProcess.md)
- [Administrator Guide](../17_AdminGuide/AdminGuide.md)
