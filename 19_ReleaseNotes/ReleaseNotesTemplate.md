# Narad - Release Notes Template

## Document Information

| Field | Value |
|---|---|
| Project | Narad - Distributed Agent Management System |
| Document Type | Release Notes Template |
| Version | 1.0.0 |
| Last Updated | 2026-07-17 |

---

## How to Use This Template

1. Copy this template for each release.
2. Replace all placeholders (enclosed in `[square brackets]`) with actual content.
3. Follow the section guidelines for what to include and what to skip.
4. Remove sections that are empty (no items to report).
5. For **major releases** (X.0.0): Include all sections.
6. For **minor releases** (X.Y.0): Include sections with content; skip empty ones.
7. For **patch releases** (X.Y.Z): Focus on Bug Fixes and Security Updates; condense other sections.
8. Store completed release notes in `19_ReleaseNotes/` with filename: `ReleaseNotes_v{X.Y.Z}.md`.

---

# Narad Release Notes - Version [X.Y.Z]

**Release Date**: [YYYY-MM-DD]
**Release Type**: [Major / Minor / Patch]
**Code Name**: [Optional release codename]
**Build Hash**: [git commit SHA or build identifier]

---

## Quick Links

| Link | URL |
|---|---|
| Docker Image (CC) | `narad/control-center:[X.Y.Z]` |
| Docker Image (Agent) | `narad/agent:[X.Y.Z]` |
| Helm Chart | `narad/helm-chart:[X.Y.Z]` |
| Binary Downloads | [Link to download page] |
| Full Changelog | [Link to changelog on GitHub] |
| Migration Guide | `06_Database/MigrationGuide.md` |

---

## Highlights

> Brief (2-3 sentences) summary of the most important changes in this release. Focus on what users and operators need to know immediately.

[Example: Narad 2.1.0 introduces the new Network Topology visualization, adds WireGuard support for agent tunnels, and resolves 23 issues including a critical memory leak in the metrics collector.]

---

## New Features

### [Feature Name]

- **Description**: [What the feature does]
- **Benefit**: [Why users should care]
- **Configuration**: [How to enable/configure; link to docs]
- **Screenshots**: [Optional: link to screenshots]
- **Related Issues**: [#issue-number](link), [#issue-number](link)

### [Feature Name]

- **Description**:
- **Benefit**:
- **Configuration**:
- **Screenshots**:
- **Related Issues**:

---

## Improvements

### [Improvement Name]

- **Description**: [What changed and how it's better]
- **Impact**: [Performance improvement, UX enhancement, etc.]
- **Migration Required**: [Yes/No; if yes, what to do]
- **Related Issues**: [#issue-number](link)

### [Improvement Name]

- **Description**:
- **Impact**:
- **Migration Required**:
- **Related Issues**:

---

## Bug Fixes

### [Bug Description / Title]

- **Severity**: [Critical / Major / Minor]
- **Symptom**: [What users experienced]
- **Root Cause**: [Brief technical explanation]
- **Fix**: [What was changed]
- **Affected Versions**: [e.g., 2.0.0 - 2.0.5]
- **Related Issues**: [#issue-number](link)

### [Bug Description / Title]

- **Severity**:
- **Symptom**:
- **Root Cause**:
- **Fix**:
- **Affected Versions**:
- **Related Issues**:

---

## Breaking Changes

> **Warning**: Breaking changes require action from users/operators when upgrading. List these prominently.

### [Breaking Change Title]

- **What Changed**: [Describe the breaking change]
- **Why**: [Reason for the breaking change]
- **Migration Path**:
  1. [Step 1]
  2. [Step 2]
  3. [Step 3]
- **Affected Components**: [Control Center / Agent / API / Database / Configuration]
- **Related Issues**: [#issue-number](link)

### [Breaking Change Title]

- **What Changed**:
- **Why**:
- **Migration Path**:
- **Affected Components**:
- **Related Issues**:

---

## Upgrade Instructions

### From [Previous Version] to [X.Y.Z]

#### Prerequisites
- [ ] Backup database before upgrading
- [ ] Review breaking changes above
- [ ] Ensure all agents are online or in maintenance mode
- [ ] Plan for [estimated downtime, if any]

#### Step 1: Database Migration

```bash
# Backup database
mysqldump -h $DB_HOST -u $DB_USER -p $DB_NAME > narad_backup_v[X.Y.Z].sql

# Run migrations
migrate -path ./migrations -database "$DATABASE_URL" up
```

#### Step 2: Upgrade Control Center

```bash
# Docker
docker pull narad/control-center:[X.Y.Z]
# Update docker-compose.yml or Helm values with new image tag
docker-compose up -d

# Helm
helm upgrade narad narad/helm-chart --version [X.Y.Z] --values values-prod.yaml
```

#### Step 3: Upgrade Agents

Agents will auto-update if `agent.auto_update.enabled = true`. Otherwise, upgrade manually:

```bash
# Manual agent upgrade
curl -L https://releases.narad.io/agent/[X.Y.Z]/narad-agent-linux-amd64 -o /usr/local/bin/narad-agent
systemctl restart narad-agent
```

#### Step 4: Verify

```bash
# Check CC version
curl https://narad-cc.example.com/api/v1/health

# Check agent versions (via CC dashboard or API)
curl -H "Authorization: Bearer $TOKEN" https://narad-cc.example.com/api/v1/agents | jq '.data[].version'
```

#### Rollback (if needed)

```bash
# Rollback database
mysql -h $DB_HOST -u $DB_USER -p $DB_NAME < narad_backup_v[X.Y.Z].sql

# Rollback CC
docker pull narad/control-center:[previous_version]
docker-compose up -d
```

---

## Known Issues

> Issues discovered during testing that will be addressed in a future release.

| ID | Description | Severity | Workaround | Target Fix |
|---|---|---|---|---|
| [issue-#] | [Description of the known issue] | [Low/Medium/High] | [Temporary workaround if available] | [Target version] |
| [issue-#] | [Description] | [Severity] | [Workaround] | [Target version] |
| | | | | |

---

## Deprecations

> Features, APIs, or configurations that are deprecated and will be removed in a future release.

| Deprecated Item | Deprecated Since | Removal Target | Replacement |
|---|---|---|---|
| `[old_config_key]` in agent config | v[X.Y.Z] | v[X+1].0.0 | Use `[new_config_key]` instead |
| `GET /api/v1/servers_old` endpoint | v[X.Y.Z] | v[X+1].0.0 | Use `GET /api/v1/servers` with `?format=new` |
| Support for MySQL 5.7 | v[X.Y.Z] | v[X+1].0.0 | Upgrade to MySQL 8.0+ |
| | | | |

---

## Security Updates

### Vulnerabilities Fixed

| CVE / ID | Description | Severity | CVSS Score | Affected Component |
|---|---|---|---|---|
| [CVE-YYYY-NNNNN] | [Brief description] | [Critical/High/Medium/Low] | [X.X] | [Component name] |
| [GHSA-xxxx-xxxx-xxxx] | [Brief description] | [Severity] | [Score] | [Component name] |
| | | | | |

### Security Improvements

- [Description of security hardening that is not tied to a specific vulnerability]
- [e.g., "Increased bcrypt cost factor from 10 to 12"]
- [e.g., "Added CSP headers to prevent XSS attacks"]

### Dependency Security Updates

| Dependency | From | To | Reason |
|---|---|---|---|
| `golang.org/x/net` | v0.17.0 | v0.23.0 | Security fix for CVE-2024-... |
| `golang-jwt/jwt` | v5.1.0 | v5.2.0 | Vulnerability fix |
| | | | |

---

## Performance Benchmarks

> Include for major releases only.

| Metric | Previous Version | This Version | Change |
|---|---|---|---|
| API p95 latency (servers list) | [X ms] | [Y ms] | [-Z% / +Z%] |
| Agent heartbeat throughput/sec | [X] | [Y] | [-Z% / +Z%] |
| Metrics ingestion throughput/sec | [X] | [Y] | [-Z% / +Z%] |
| Memory usage (CC idle) | [X MB] | [Y MB] | [-Z% / +Z%] |
| Memory usage (CC under load) | [X MB] | [Y MB] | [-Z% / +Z%] |
| Agent memory usage | [X MB] | [Y MB] | [-Z% / +Z%] |
| Dashboard page load time | [X s] | [Y s] | [-Z% / +Z%] |

---

## Database Changes

| Migration | Description | Type | Reversible |
|---|---|---|---|
| `0000XX_name.up.sql` | [Description of schema change] | [Add/Drop/Alter] | [Yes/No] |
| `0000XX_name.up.sql` | [Description] | [Type] | [Yes/No] |
| | | | |

---

## Configuration Changes

### New Configuration Options

| Key | Type | Default | Description |
|---|---|---|---|
| `[config.path]` | [string/int/bool] | [default] | [Description] |
| | | | |

### Changed Defaults

| Key | Old Default | New Default | Reason |
|---|---|---|---|
| `[config.path]` | [old default] | [new default] | [Reason for change] |
| | | | |

### Removed Configuration Options

| Key | Replacement |
|---|---|
| `[config.path]` | Use `[new.config.path]` instead |
| | |

---

## API Changes

### New Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/[new-path]` | [Description] |
| | | |

### Modified Endpoints

| Method | Path | Change |
|---|---|---|
| `POST` | `/api/v1/[path]` | [Description of what changed in request/response] |
| | | |

### Deprecated Endpoints

| Method | Path | Sunset Date | Replacement |
|---|---|---|---|
| `GET` | `/api/v1/[old-path]` | [YYYY-MM-DD] | `GET /api/v1/[new-path]` |
| | | | |

---

## Contributors

### Development Team

| Name | Role | Contributions |
|---|---|---|
| [Name] | [Developer/Lead/etc.] | [e.g., "Tunnel encryption module", "Dashboard redesign"] |
| [Name] | [Role] | [Contributions] |
| | | |

### Community Contributors

| Name | GitHub | Contributions |
|---|---|---|
| [Name] | [@github-handle] | [PR #xxx: Description] |
| | | |

---

## Metrics

> Automation-friendly summary for release tracking.

```yaml
release:
  version: "[X.Y.Z]"
  date: "[YYYY-MM-DD]"
  type: "[major/minor/patch]"
  changes:
    features: [N]
    improvements: [N]
    bug_fixes: [N]
    breaking_changes: [N]
    security_fixes: [N]
    deprecations: [N]
  contributors:
    internal: [N]
    community: [N]
  issues_closed: [N]
  pull_requests_merged: [N]
  commits: [N]
  files_changed: [N]
  lines_added: [N]
  lines_removed: [N]
```

---

## Feedback

We value your feedback. Please report issues or suggestions through:

- **GitHub Issues**: [https://github.com/your-org/narad/issues](https://github.com/your-org/narad/issues)
- **Slack Channel**: `#narad-users`
- **Email**: narad-feedback@[company].com

---

## Appendix

### Full Changelog

> Generate with: `git log --oneline v[previous]..v[current]`

```
[commit-hash] [commit message]
[commit-hash] [commit message]
...
```

### Docker Image Digests

| Image | Digest |
|---|---|
| `narad/control-center:[X.Y.Z]` | `sha256:[digest]` |
| `narad/agent:[X.Y.Z]` | `sha256:[digest]` |

### Artifact Checksums

| File | SHA256 |
|---|---|
| `narad-agent-linux-amd64` | `[sha256]` |
| `narad-agent-linux-arm64` | `[sha256]` |
| `narad-agent-windows-amd64.exe` | `[sha256]` |

---

## Minor Release Template (Simplified)

For minor releases, use this condensed format:

```markdown
# Narad Release Notes - Version [X.Y.Z]

**Release Date**: [YYYY-MM-DD]
**Release Type**: Minor
**Build Hash**: [git SHA]

---

## Highlights
[1-2 sentences]

## What's New
- **[Feature]**: [Description]
- **[Improvement]**: [Description]

## Bug Fixes
- [Description] ([#issue](link))
- [Description] ([#issue](link))

## Upgrade Instructions
[Brief instructions; link to full guide]

## Known Issues
- [Issue] (Workaround: [workaround])

## Contributors
[List of contributors]
```

## Patch Release Template (Simplified)

For patch releases, use this condensed format:

```markdown
# Narad Release Notes - Version [X.Y.Z]

**Release Date**: [YYYY-MM-DD]
**Release Type**: Patch (bug fixes and security)
**Build Hash**: [git SHA]

---

## Bug Fixes
- **[Severity]**: [Description] ([#issue](link))
- **[Severity]**: [Description] ([#issue](link))

## Security
- [CVE/Description] ([#issue](link))

## Upgrade
[Docker pull command or brief instructions]
```
