# Narad Admin Guide — Deployment

> **Status:** Approved | **Version:** 1.0 | **Audience:** DevOps / SRE

## Deployment Options

| Method | Use Case | Complexity |
|--------|----------|------------|
| Windows Native | Single-server dev/prod | Low |
| Docker Compose | Multi-service local | Medium |
| Kubernetes | Production cluster | High |
| Silent Install | Mass deployment | Low |

## Docker Compose Deployment

```bash
git clone https://github.com/algoiq/narad
cd narad
cp .env.example .env
# Edit .env with your settings
docker compose up -d postgres redis nats
docker compose up -d ncc dashboard
```

## Kubernetes Deployment

```bash
kubectl apply -f deploy/kubernetes/namespace.yaml
kubectl apply -f deploy/kubernetes/configmap.yaml
kubectl apply -f deploy/kubernetes/postgres.yaml
kubectl apply -f deploy/kubernetes/ncc-deployment.yaml
```

## Windows Deployment

1. Run `SetupWizard.exe` or navigate to `/setup` in browser
2. Follow 14-step guided installer
3. Or silent: `NaradInstaller.exe /silent /config=install-config.json`

## Linux Deployment

```bash
chmod +x scripts/bootstrap.sh
./scripts/bootstrap.sh
make build
make up
```

## Environment Variables

See `.env.example` for all 26 configuration variables.

## Post-Deployment Checklist

- [ ] NCC API healthy: `curl localhost:8080/api/v1/health`
- [ ] Dashboard accessible: `http://localhost:5173`
- [ ] Agent registered: Check `/servers` page
- [ ] Database connected: Check `/diagnostics`
- [ ] Backups configured
- [ ] Monitoring active: `curl localhost:8080/metrics`

## Rollback

```bash
# Docker
docker compose down
docker compose -f docker-compose.yml up -d

# Database
psql narad < backup-2026-07-18.sql
```
