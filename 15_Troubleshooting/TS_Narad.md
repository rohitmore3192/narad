# Narad Troubleshooting — Narad Platform Itself

> **Status:** Approved | **Version:** 1.0

## ERR-NCC-001: NCC Fails to Start

**Symptoms:** `bin/ncc.exe` exits immediately. Log shows "failed to connect to database".

**Resolution:**
1. Verify PostgreSQL running: `pg_isready -h localhost -p 2022`
2. Check credentials: Match `.env` with database settings
3. Verify database exists: `psql -U narad -c "\l"`
4. Check port: `netstat -ano | findstr 2022`

## ERR-NCC-002: Dashboard Shows Blank Page

**Symptoms:** `http://localhost:5173` loads white screen.

**Resolution:**
1. Check browser console for JS errors
2. Verify NCC is running: `curl localhost:8080/api/v1/health`
3. Clear localStorage: `localStorage.clear()` in browser console
4. Hard refresh: Ctrl+Shift+R

## ERR-NCC-003: API Returns 500

**Symptoms:** All API calls return 500 Internal Server Error.

**Resolution:**
1. Check NCC logs: `tail -f /var/log/narad/ncc.log`
2. Verify database connectivity: Check DB pool status
3. Check Redis: `redis-cli ping`
4. Verify NATS: `nats server check connection`

## ERR-INSTALL-001: Setup Wizard Database Test Fails

**Symptoms:** "Test Connection" button shows X.

**Resolution:**
1. Verify credentials: host, port, database name, user, password
2. Check firewall: port 2022 must be accessible
3. Verify PostgreSQL accepts connections: check `pg_hba.conf`
4. For remote DB: ensure `listen_addresses = '*'` in postgresql.conf

## ERR-INSTALL-002: Agent Can't Register

**Symptoms:** Agent starts but shows "registration failed".

**Resolution:**
1. Verify NCC URL in agent config
2. Check port 8443 accessible from agent server
3. Verify agent token hasn't expired
4. Check NCC logs for registration errors
