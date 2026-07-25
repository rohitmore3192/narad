# Narad Troubleshooting — Known Issues & Common Problems

> **Status:** Approved | **Version:** 1.0 | **Audience:** All Users

## WSL2 / Docker Engine Not Starting

**Symptom:** `docker ps` returns 500 error. "request returned 500 Internal Server Error"

**Root Cause:** WSL2 optional component installed but system not rebooted.

**Resolution:**
1. Reboot Windows
2. Wait for Docker Desktop to initialize (30-60 seconds)
3. Verify: `wsl --status`
4. Test: `docker ps`

## TypeScript Compilation Errors

**Symptom:** `npm run build` fails with TS6133/TS2304 errors.

**Resolution:**
1. Clean: `rm -rf node_modules package-lock.json`
2. Reinstall: `npm ci`
3. Rebuild: `npm run build`
4. If persistent: `npx tsc --noEmit` to see all errors

## PostgreSQL Port Conflicts

**Symptom:** Multiple PostgreSQL instances. Port 5432 already in use.

**Resolution:**
1. Check: `netstat -ano | findstr 5432`
2. Configure port: Set `NARAD_DB_PORT=2022` in `.env`
3. Or stop conflicting instance: `sc stop postgresql-x64-XX`

## Redis Connection Refused

**Symptom:** NCC warns "Redis unavailable — continuing without cache"

**Resolution:**
1. Start Redis: `redis-server`
2. Check port: `redis-cli ping` → should return PONG
3. Verify config: `NARAD_REDIS_HOST=localhost`, `NARAD_REDIS_PORT=6379`

## NATS Not Starting

**Symptom:** Event publishing fails silently.

**Resolution:**
1. Install: `go install github.com/nats-io/nats-server/v2@latest`
2. Start: `nats-server -p 4222 -m 8222 -js`
3. Verify: `nats server check connection`

## Dashboard Shows Mock Data

**Symptom:** Pages show hardcoded data instead of real server info.

**Resolution:**
1. Ensure NCC is running: `curl localhost:8080/api/v1/health`
2. Login with real credentials (not hardcoded demo users)
3. Add servers via API or Setup Wizard
4. Refresh page

## Certificate Errors

**Symptom:** Agent can't connect. "certificate verify failed" in logs.

**Resolution:**
1. Check certificate expiry: `openssl x509 -in cert.pem -noout -enddate`
2. Renew via Vault PKI or manual cert generation
3. For dev: set `NARAD_SKIP_TLS_VERIFY=true` (not for production!)
