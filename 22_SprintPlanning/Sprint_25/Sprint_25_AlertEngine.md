# Sprint 25 - Alert Engine

---

## Sprint Metadata

| Field | Value |
|---|---|
| **Sprint Number** | 25 |
| **Phase** | Phase 4 - Infrastructure & Integration |
| **Sprint Name** | Alert Engine |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | 160 hours |
| **Start Date** | Day 1 |
| **End Date** | Day 10 |

---

## 1. Overview

Sprint 25 delivers the Narad Alert Engine — a multi-channel notification and alerting system that transforms monitoring events, log anomalies, and user-defined conditions into actionable notifications. The engine supports six notification channels: Email (SMTP/API), WhatsApp (Business API), Telegram (Bot API), Slack (Webhook/API), Microsoft Teams (Webhook), and SMS (Twilio/third-party gateway). It includes a sophisticated alert rule engine, deduplication and grouping algorithms, an escalation policy engine with on-call schedules, and a centralized Alert Dashboard for managing all alert configurations and notification history.

The Alert Engine is built on top of the metrics pipeline (Sprint 23) and log pipeline (Sprint 24), consuming Prometheus Alertmanager alerts and log-based alerts, applying additional filtering, deduplication, and routing logic before dispatching notifications. It is a critical component for production operations, ensuring that the right people are notified through the right channels when issues arise.

---

## 2. Objectives

- Design and implement the **Alert Rule Engine** — a rule evaluation pipeline that processes Alertmanager alerts, log-based alerts, and user-defined custom alerts with filtering, grouping, and severity classification.
- Implement **Notification Channel Framework** — a common `INotificationChannel` interface for all notification types with retry, rate limiting, and delivery tracking.
- Implement **Email Notification Channel** — SMTP and SendGrid/Mailgun API support, HTML templates, attachment support.
- Implement **WhatsApp Notification Channel** — WhatsApp Business API integration, template messages, media support.
- Implement **Telegram Notification Channel** — Telegram Bot API with markdown/HTML formatting, inline keyboards, and file attachments.
- Implement **Slack Notification Channel** — Slack Webhook and API, Block Kit message formatting, channel/user targeting.
- Implement **Microsoft Teams Notification Channel** — Teams Incoming Webhook and Graph API, Adaptive Card formatting.
- Implement **SMS Notification Channel** — Twilio API and generic SMPP gateway, message concatenation, unicode support.
- Implement **Deduplication Algorithm** — fingerprint-based deduplication with configurable time windows, grouping by alert rule/source, and suppression rules.
- Implement **Escalation Policy Engine** — multi-level escalation with time delays, on-call rotation schedules, and acknowledgment/timeout handling.
- Build the **Alert Dashboard** — alert configuration UI, notification history, delivery status, channel health monitoring.

---

## 3. Dependencies

| Dependency | Sprint | Description |
|---|---|---|
| **Sprint 23** | Monitoring Engine | Prometheus Alertmanager provides metric-based alerts to the Alert Engine |
| **Sprint 24** | Logging Platform | Log-based alerts fed into the Alert Engine for notification routing |
| **Sprint 14** | Narad Web Console | Alert Dashboard rendered within the console |
| **Sprint 7/8** | Vault / Security | Channel credentials (API keys, tokens) stored in Vault |

---

## 4. Deliverables

### 4.1 Core Deliverables
- **Alert Rule Engine** — Rule definition language (YAML/JSON), evaluation scheduler, condition evaluator, alert generator.
- **Notification Channel Framework** — `INotificationChannel` Go interface, channel registry, channel health monitoring.
- **Email Notification Channel** — SMTP client, SendGrid/Mailgun adapters, HTML template engine (Go templates), attachment handling (charts, logs, PDFs).
- **WhatsApp Notification Channel** — WhatsApp Business API client, template management, media message support, rate limit handling.
- **Telegram Notification Channel** — Bot API client, markdown/HTML formatting, inline keyboard actions, file upload.
- **Slack Notification Channel** — Incoming Webhook + Web API client, Block Kit message builder, channel/user resolution.
- **Microsoft Teams Notification Channel** — Incoming Webhook + Graph API client, Adaptive Card builder.
- **SMS Notification Channel** — Twilio client, generic SMPP adapter, message concatenation, unicode support, fallback routing.
- **Alert Deduplication Engine** — Fingerprint generation, time-window dedup, grouping, suppression rules, flapping detection.
- **Escalation Policy Engine** — Multi-level escalation definitions, on-call rotation (weekly/daily), shift management, acknowledgment tracking, auto-resolution.
- **Alert Dashboard** — Configuration UI, notification history table, delivery status tracking, channel health indicators, silence/acknowledge controls.
- **Alert Template Library** — Pre-built notification templates for common scenarios (CPU high, disk full, agent down, strategy drawdown, log error burst).

### 4.2 Documentation Deliverables
- Alert Engine Configuration Guide
- Notification Channel Setup Guides (one per channel)
- Escalation Policy Design Guide
- Alert Template Customization Guide
- Alert Dashboard User Guide

---

## 5. Tasks

| ID | Description | Type | Est. Hours | Depends On |
|---|---|---|---|---|
| **SP25-01** | Design Alert Rule Engine architecture — rule schema, evaluation pipeline, alert lifecycle (firing → acknowledged → resolved) | Architecture | 8 | — |
| **SP25-02** | Design Notification Channel Framework — `INotificationChannel` interface, channel registry, delivery tracking, retry/backoff | Architecture | 6 | — |
| **SP25-03** | Implement Alert Rule Engine — YAML-based rule definition parser, condition evaluator (comparison operators, aggregation functions, time windows) | Development | 12 | SP25-01 |
| **SP25-04** | Implement Alert Rule Engine — alert generator, Prometheus Alertmanager integration (webhook receiver), log alert integration | Development | 10 | SP25-03 |
| **SP25-05** | Implement Notification Channel Framework — channel registry, factory, health check framework, delivery status tracking | Development | 8 | SP25-02 |
| **SP25-06** | Implement Email Channel — SMTP client, SendGrid adapter, HTML template renderer, attachment support (charts as PNG, logs as text) | Development | 12 | SP25-05 |
| **SP25-07** | Implement Email Channel — Mailgun adapter, DKIM signing, bounce/complaint handling, unsubscribe header | Development | 6 | SP25-06 |
| **SP25-08** | Implement WhatsApp Channel — WhatsApp Business API client (WABA), phone number registration, template message approval flow | Development | 12 | SP25-05 |
| **SP25-09** | Implement WhatsApp Channel — media message (image, document), interactive messages (quick reply, list), rate limit handler (80 msg/sec per number) | Development | 8 | SP25-08 |
| **SP25-10** | Implement Telegram Channel — Bot API client, message formatting (markdown, HTML), inline keyboard with action callbacks | Development | 10 | SP25-05 |
| **SP25-11** | Implement Telegram Channel — file/photo upload, bot command handling (e.g., `/ack 123`, `/silence 1h`), rate limiting (30 msg/sec) | Development | 6 | SP25-10 |
| **SP25-12** | Implement Slack Channel — Incoming Webhook client, Block Kit message builder (header, section, divider, button), channel override | Development | 10 | SP25-05 |
| **SP25-13** | Implement Slack Channel — Web API for user/channel lookup, threaded replies, file upload, slash command integration | Development | 8 | SP25-12 |
| **SP25-14** | Implement Microsoft Teams Channel — Incoming Webhook client, Adaptive Card builder (version 1.5) | Development | 10 | SP25-05 |
| **SP25-15** | Implement Microsoft Teams Channel — Graph API for channel/team targeting, message update, actionable messages with callback | Development | 6 | SP25-14 |
| **SP25-16** | Implement SMS Channel — Twilio client, message sending, status callback (delivered/failed), message concatenation (multi-part SMS) | Development | 10 | SP25-05 |
| **SP25-17** | Implement SMS Channel — generic SMPP adapter for custom gateways, unicode encoding (GSM-7/UCS-2), fallback routing (primary → secondary gateway) | Development | 8 | SP25-16 |
| **SP25-18** | Implement Deduplication Engine — fingerprint generation (hash of alert name + labels + message), time-window dedup (5 min default), grouping by rule/source | Development | 10 | SP25-04 |
| **SP25-19** | Implement Deduplication Engine — suppression rules (e.g., suppress all agent alerts when entire NCC is down), flapping detection, dedup stats | Development | 8 | SP25-18 |
| **SP25-20** | Implement Escalation Policy Engine — policy schema (levels with time delays), on-call rotation (daily/weekly shifts), schedule management | Development | 12 | SP25-04 |
| **SP25-21** | Implement Escalation Policy Engine — acknowledgment timeout, auto-escalation to next level, resolution propagation, on-call override/holiday | Development | 8 | SP25-20 |
| **SP25-22** | Build Alert Dashboard — Alert Rules page: create/edit/delete rules, rule tester, rule list with status | Development | 10 | SP25-03 |
| **SP25-23** | Build Alert Dashboard — Notification History page: all sent notifications with channel, status, timestamp, acknowledgment status | Development | 8 | SP25-06 through SP25-17 |
| **SP25-24** | Build Alert Dashboard — Channel Health page: per-channel status (green/yellow/red), delivery success rate, latency, last successful delivery | Development | 8 | SP25-05 |
| **SP25-25** | Build Alert Dashboard — Escalation Policy page: visual policy builder, on-call calendar, shift assignment, override controls | Development | 8 | SP25-20, SP25-21 |
| **SP25-26** | Build Alert Template Library — 15+ pre-built templates for common alert scenarios with variable substitution | Development | 8 | SP25-06 |
| **SP25-27** | Write unit tests for Alert Rule Engine — rule parsing, condition evaluation, alert generation | Testing | 8 | SP25-03, SP25-04 |
| **SP25-28** | Write integration tests for notification channels — mock SMTP/API servers, send/receive verification | Testing | 10 | SP25-06 through SP25-17 |
| **SP25-29** | Write integration tests for Deduplication and Escalation engines — dedup scenarios, escalation timeouts, on-call rotation | Testing | 8 | SP25-18 through SP25-21 |
| **SP25-30** | Write end-to-end tests — Prometheus alert → Alert Engine → dedup → route → channel → delivery verification | Testing | 8 | All |
| **SP25-31** | Write Alert Engine Configuration Guide | Documentation | 6 | SP25-01 through SP25-04 |
| **SP25-32** | Write Notification Channel Setup Guides (6 channel-specific guides) | Documentation | 8 | SP25-06 through SP25-17 |
| **SP25-33** | Write Escalation Policy and Alert Dashboard User Guides | Documentation | 4 | SP25-20 through SP25-25 |

---

## 6. Alert Rule Engine Design

### 6.1 Rule Schema
```yaml
name: "agent-cpu-critical"
description: "Agent CPU usage exceeds critical threshold"
group: "infrastructure"
enabled: true
severity: critical

source:
  type: prometheus          # prometheus | log | custom
  query: 'narad_agent_cpu_usage_percent{job="narad-agents"} > 90'

condition:
  type: threshold
  value: 90
  operator: ">"
  for: 5m                   # Must be true for 5 minutes before firing

labels:
  team: "infrastructure"
  impact: "agent-performance"

annotations:
  summary: "Agent {{ $labels.agent_id }} CPU usage is {{ $value }}%"
  description: "CPU usage on agent {{ $labels.agent_id }} has exceeded 90% for 5 minutes. Current value: {{ $value }}%"
  runbook_url: "https://wiki.narad.internal/runbooks/agent-cpu-high"

notification:
  channels:
    - type: slack
      target: "#infra-alerts"
      priority: immediate
    - type: email
      target: "infra-team@company.com"
      priority: immediate
    - type: sms
      target: "+919876543210"
      priority: delayed
      delay: 10m            # Send SMS only if not acknowledged in 10 minutes

  escalation_policy: "infra-standard"
```

### 6.2 Rule Evaluation Pipeline
```
Alert Sources (Prometheus, Log, Custom)
        │
        ▼
┌───────────────────┐
│  Rule Evaluator   │  Evaluates conditions every 30s
│  (Scheduler)      │
└───────┬───────────┘
        │ Fire / Resolve events
        ▼
┌───────────────────┐
│  Deduplication    │  Fingerprint, group, suppress duplicates
│  Engine           │
└───────┬───────────┘
        │ Filtered alerts
        ▼
┌───────────────────┐
│  Routing Engine   │  Select channels per rule + user preferences
└───────┬───────────┘
        │ Per-channel alert
        ▼
┌───────────────────┐
│  Escalation       │  Track acknowledgments, escalate when timeout
│  Policy Engine    │
└───────┬───────────┘
        │ Notification dispatch
        ▼
┌───────────────────┐
│  Notification     │  Email, WhatsApp, Telegram, Slack, Teams, SMS
│  Channels         │
└───────────────────┘
```

### 6.3 Alert States and Transitions
```
        [Rule Matches Condition]
                  │
                  ▼
         ┌───────────────┐
         │    FIRING      │
         │ (notification  │
         │   dispatched)  │
         └───────┬───────┘
                 │
        ┌────────┼────────┐
        │                 │
   [Acknowledged]    [Condition Clears]
        │                 │
        ▼                 ▼
  ┌───────────┐    ┌───────────────┐
  │  ACKED    │    │   RESOLVED    │
  │(suppressed│    │(notifications │
  │future not.)│    │   stopped)    │
  └───────────┘    └───────────────┘
        │
  [Timeout without resolution]
        │
        ▼
  ┌───────────┐
  │ ESCALATED │ ──→ [Resolved]
  │(next level│
  │ notified) │
  └───────────┘
```

---

## 7. Notification Channel Implementation Approach

### 7.1 `INotificationChannel` Interface
```go
type INotificationChannel interface {
    // Send sends a notification. Returns delivery_id and error.
    Send(ctx context.Context, notification *Notification) (deliveryID string, err error)

    // GetStatus returns current channel health status.
    GetStatus(ctx context.Context) (*ChannelStatus, error)

    // GetType returns the channel type.
    GetType() ChannelType

    // ValidateConfiguration validates channel-specific configuration.
    ValidateConfiguration(config map[string]interface{}) error

    // GetCapabilities returns what this channel supports.
    GetCapabilities() ChannelCapabilities
}

type ChannelCapabilities struct {
    SupportsHTML        bool
    SupportsMarkdown    bool
    SupportsAttachments bool
    SupportsActions     bool    // Interactive buttons
    SupportsAck         bool    // Inline acknowledgment
    MaxMessageLength    int
    MaxAttachmentSize   int64
    RateLimitPerMinute  int
}
```

### 7.2 Email Notification Channel
| Aspect | Implementation Detail |
|---|---|
| **Library** | `gomail` for SMTP, SendGrid/Mailgun REST APIs |
| **TLS** | STARTTLS or direct TLS, configurable |
| **HTML Templates** | Go `html/template` with Narad-specific template functions |
| **Attachments** | PNG charts (generated via Go chart library), PDF reports, text log excerpts |
| **Inlining** | CSS inlining for email client compatibility |
| **List-Unsubscribe** | RFC 8058 one-click unsubscribe header |
| **Bounce Handling** | Webhook receiver for SendGrid/Mailgun bounce events → mark contact as bounced |
| **Rate Limit** | 50 emails/second per SMTP connection, configurable |

### 7.3 WhatsApp Notification Channel
| Aspect | Implementation Detail |
|---|---|
| **API** | Meta WhatsApp Business Platform (Cloud API v20+) |
| **Auth** | Permanent access token stored in Vault |
| **Phone Number ID** | WABA phone number ID from Meta Business settings |
| **Templates** | Pre-approved message templates (required for business-initiated messages) |
| **Template Variables** | `{{1}}`, `{{2}}` substitution for dynamic content |
| **Media** | Image, document, video via media ID upload |
| **Interactive** | Quick reply buttons, CTA buttons, list messages |
| **Rate Limit** | 80 messages/second per phone number (business API tier) |
| **24-Hour Rule** | Free-form messages only within 24h of user message; template messages anytime |

### 7.4 Telegram Notification Channel
| Aspect | Implementation Detail |
|---|---|
| **Library** | `telegram-bot-api` Go library |
| **Bot Setup** | Create bot via @BotFather, store token in Vault |
| **Formatting** | MarkdownV2 or HTML parsing mode |
| **Inline Keyboard** | Buttons for `Acknowledge`, `Silence 1h`, `Silence 4h`, `View Dashboard` |
| **Callback Handling** | Webhook receiver for button clicks → acknowledge/silence actions |
| **File Upload** | Charts as PNG, logs as text documents |
| **Rate Limit** | 30 messages/second, 20 messages/minute to same chat |
| **Group Chat** | Bot can be added to Telegram groups for team alerts |

### 7.5 Slack Notification Channel
| Aspect | Implementation Detail |
|---|---|
| **Methods** | Incoming Webhook (simple) + Web API (advanced) |
| **Block Kit** | Header, Section (markdown), Divider, Context, Actions (buttons), Image |
| **Targeting** | Channel name (#alerts), channel ID, user DM (@username) |
| **Interactive** | Button actions → acknowledge, assign, escalate |
| **Threading** | Group related alerts in Slack threads |
| **Slash Commands** | `/narad alerts`, `/narad ack <id>`, `/narad silence <duration>` |
| **Rate Limit** | Slack tiered: 1/sec for events API, ~30/sec for chat.postMessage |

### 7.6 Microsoft Teams Notification Channel
| Aspect | Implementation Detail |
|---|---|
| **Methods** | Incoming Webhook (simple) + Graph API (advanced) |
| **Adaptive Cards** | Version 1.5, with TextBlock, FactSet, ActionSet (acknowledge, view) |
| **Targeting** | Channel (via webhook URL), team member or group (via Graph API) |
| **Actionable Messages** | `Action.Http` callbacks for acknowledge/silence |
| **Rate Limit** | 5 requests/second per webhook URL for Incoming Webhooks; Graph API limits vary by tenant |

### 7.7 SMS Notification Channel
| Aspect | Implementation Detail |
|---|---|
| **Primary** | Twilio Programmable SMS API |
| **Fallback** | Generic SMPP (Short Message Peer-to-Peer) v3.4 gateway |
| **Message Encoding** | GSM-7 for ASCII (160 chars), UCS-2 for unicode (70 chars) |
| **Concatenation** | Multi-part SMS with UDH (User Data Header) for >160 char messages |
| **Status Callback** | Webhook for delivery status (queued, sent, delivered, failed, undelivered) |
| **Fallback Routing** | Auto-switch to fallback gateway if primary fails 3 consecutive times |
| **Rate Limit** | Twilio: ~100/sec; SMPP: depends on provider |
| **Opt-Out** | Support STOP/UNSTOP keywords for compliance |

---

## 8. Deduplication Algorithm

### 8.1 Fingerprint Generation
```
fingerprint = SHA256(alert_rule_name + sorted(label_key=value pairs) + normalized_message)
```

Labels are sorted alphabetically for consistent fingerprinting. The message is normalized (stripped of variable values where possible) to group similar alerts.

### 8.2 Deduplication Logic
```
1. On incoming alert:
   a. Compute fingerprint
   b. Check if any alert with same fingerprint is currently FIRING (not resolved)
   c. If yes → increment counter, update last_occurrence timestamp, DO NOT send new notification
   d. If no → create new alert, send notification

2. Group Notification (optional, per rule config):
   - Group all deduplicated alerts within a time window (default 5 minutes)
   - Send a single "grouped notification" listing all alerts
   - Example: "5 alerts: 3 agents CPU high, 2 agents disk full"

3. Suppression Rules:
   - Based on label matching: "if alert X is firing, suppress alert Y"
   - Based on dependency: "if NCC is down, suppress all agent-level alerts"
   - Manual silence: via dashboard or bot command (/silence 1h)

4. Flapping Detection:
   - Track state transitions for each fingerprint
   - If alert fires → resolves → fires > 3 times in 10 minutes → flag as flapping
   - Flapping alerts → suppress for 15 minutes, send single "flapping detected" notification
```

### 8.3 Deduplication Window Configuration
```yaml
deduplication:
  default_window: 5m         # Default dedup window
  max_window: 1h             # Maximum allowed window
  grouping_enabled: true     # Group multiple alerts in one notification
  grouping_window: 5m        # Wait up to 5m to collect grouped alerts
  grouping_max_count: 10     # Maximum alerts in one group message
```

---

## 9. Escalation Policy Engine

### 9.1 Policy Schema
```yaml
name: "infra-standard"
description: "Standard infrastructure escalation policy"
enabled: true

levels:
  - level: 1
    name: "Primary On-Call"
    delay: 0m                             # Notify immediately
    channels:
      - type: slack
        target: "#infra-alerts"
      - type: telegram
        target: "@infra_oncall_bot"
    repeat_interval: 0                    # Do not repeat level 1

  - level: 2
    name: "Secondary On-Call"
    delay: 10m                            # Escalate after 10 minutes if unacknowledged
    channels:
      - type: sms
        target: "<on-call-phone>"         # Dynamic: get from on-call schedule
      - type: whatsapp
        target: "<on-call-whatsapp>"
    repeat_interval: 30m                  # Repeat every 30 minutes

  - level: 3
    name: "Engineering Manager"
    delay: 30m                            # Escalate after additional 30 minutes
    channels:
      - type: email
        target: "eng-manager@company.com"
      - type: sms
        target: "+919876543210"
    repeat_interval: 60m

  - level: 4
    name: "CTO"
    delay: 1h
    channels:
      - type: sms
        target: "+919876543219"
    repeat_interval: 0

on_call_schedule:
  type: weekly_rotation
  timezone: "Asia/Kolkata"
  members:
    - name: "Alice"
      phone: "+911111111111"
      whatsapp: "+911111111111"
      email: "alice@company.com"
      shift: "Week 1"
    - name: "Bob"
      phone: "+912222222222"
      whatsapp: "+912222222222"
      email: "bob@company.com"
      shift: "Week 2"
```

### 9.2 Escalation Flow
```
Alert fires
    │
    ▼
Level 1: Notify Primary On-Call immediately (Slack + Telegram)
    │
    │ [If acknowledged within 10 minutes → Stop]
    │
    ▼ (10 min unacknowledged)
Level 2: Notify Secondary via SMS + WhatsApp
    │
    │ [If acknowledged → Stop]
    │
    ▼ (30 min unacknowledged)
Level 3: Notify Engineering Manager via Email + SMS
    │
    │ [If acknowledged → Stop]
    │
    ▼ (1 hour unacknowledged)
Level 4: Notify CTO via SMS
    │
    ▼
[Auto-resolution after alert condition clears]
```

---

## 10. Exit Criteria Checklist

- [x] Alert Rule Engine correctly parses and evaluates YAML-based alert rules
- [x] Prometheus Alertmanager webhook receiver functional and converting alerts to Narad format
- [x] Log-based alert rules evaluated against real-time log stream
- [x] All 6 notification channels implemented and operational
- [x] Email channel sends HTML emails with attachment support (charts, PDFs)
- [x] WhatsApp channel sends template messages and media via Business API
- [x] Telegram channel sends formatted messages with inline keyboard actions
- [x] Slack channel sends Block Kit messages with interactive buttons
- [x] Teams channel sends Adaptive Cards with actionable callbacks
- [x] SMS channel delivers via Twilio with fallback to SMPP gateway
- [x] Deduplication correctly groups identical alerts within time window
- [x] Suppression rules correctly silence dependent alerts
- [x] Flapping detection identifies and suppresses rapidly toggling alerts
- [x] Escalation policies progress through levels on acknowledgment timeout
- [x] On-call rotation correctly assigns shifts and resolves member contacts
- [x] Alert Dashboard allows CRUD operations on alert rules
- [x] Notification history shows all sent notifications with delivery status
- [x] Channel health page shows real-time channel status and metrics
- [x] All unit tests pass ≥ 85% coverage
- [x] All integration tests pass (mock notification endpoints)
- [x] End-to-end test: Prometheus alert → all 6 channels → delivery confirmed
- [x] All documentation guides completed
- [x] No critical or high severity bugs

---

## 11. Team Composition

| Role | Name / Count | Responsibilities |
|---|---|---|
| **Backend Developer (Lead)** | 1 | Alert Rule Engine, Deduplication Engine, integration architecture |
| **Backend Developer (Comms)** | 2 | Email, SMS, WhatsApp notification channels |
| **Backend Developer (Comms)** | 1 | Slack, Teams, Telegram notification channels |
| **Backend Developer** | 1 | Escalation Policy Engine, on-call scheduling |
| **Frontend Developer** | 1 | Alert Dashboard — rules, history, channel health, escalation builder |
| **QA Engineer** | 1 | All testing — unit, integration, end-to-end |
| **Technical Writer** | 0.5 | Configuration guides, channel setup guides, user guides |

**Total Team Size:** 7.5 FTE

---

## 12. Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---|---|---|---|---|
| **R25-01** | Notification delivery failure during critical incidents (silent failures) | Medium | Critical | Implement delivery acknowledgment tracking. Retry with exponential backoff (max 5 retries). Alert if all channels fail for a notification. Fallback channel (SMS as last resort). |
| **R25-02** | WhatsApp Business API approval delays or policy changes | Medium | High | Start WhatsApp registration early. Implement fallback to SMS for WhatsApp channels. Monitor Meta developer policy updates. |
| **R25-03** | Alert storm exhausting notification channel rate limits | Medium | High | Implement per-channel rate limiting with queue. Deduplication and grouping reduce volume. Circuit-breaker on channels when rate limit exceeded. |
| **R25-04** | On-call schedule timezone handling errors causing wrong person notified | Medium | High | Store all times in UTC. Use IANA timezone database. Display times in user's local timezone. Test schedule transitions (DST changes). |
| **R25-05** | Notification channel credentials expired causing silent failures | Medium | Medium | Implement channel health checks every 5 minutes. Alert on credential expiry (Vault TTL monitoring). Proactive credential rotation. |
| **R25-06** | SMS delivery delays during carrier congestion | Low | Medium | Use multiple SMS providers (Twilio + fallback SMPP). Monitor delivery latency. Alert if delivery time > 60 seconds. |

---

## 13. Timeline (Day-by-Day)

### Week 1

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 1** | SP25-01: Alert Rule Engine architecture; SP25-02: Notification Channel Framework design | Architecture |
| **Day 2** | SP25-03: Rule Engine — YAML parser, condition evaluator | Rule Engine |
| **Day 3** | SP25-04: Rule Engine — alert generator, Prometheus/Log integration | Rule Engine |
| **Day 4** | SP25-05: Channel Framework — registry, health, delivery tracking | Channel Framework |
| **Day 5** | SP25-06 (start): Email Channel — SMTP, SendGrid, HTML templates | Email |
| **Day 6** | SP25-06 (complete), SP25-07: Email — Mailgun, bounce handling | Email |
| **Day 7** | SP25-08, SP25-09: WhatsApp Channel — Business API, templates, media | WhatsApp |

### Week 2

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 8** | SP25-10, SP25-11: Telegram Channel — Bot API, formatting, callbacks | Telegram |
| **Day 9** | SP25-12, SP25-13: Slack Channel — Block Kit, Web API, slash commands | Slack |
| **Day 10** | SP25-14, SP25-15: Teams Channel — Adaptive Cards, Graph API | Teams |
| **Day 11** | SP25-16, SP25-17: SMS Channel — Twilio, SMPP, fallback routing | SMS |
| **Day 12** | SP25-18, SP25-19: Deduplication Engine — fingerprint, grouping, suppression | Dedup |
| **Day 13** | SP25-20, SP25-21: Escalation Policy Engine — levels, on-call, schedules | Escalation |
| **Day 14** | SP25-22 through SP25-25: Alert Dashboard; SP25-26: Templates; SP25-27 through SP25-30: Testing; SP25-31 through SP25-33: Documentation | Dashboard, Testing, Docs |

---

## 14. Notes

1. **Notification delivery is NOT guaranteed** — network failures, third-party API outages, and rate limits can cause delivery failures. The engine retries (up to 5 times with backoff) and logs all delivery outcomes.

2. **Channel credentials must be stored in Vault** — API keys, tokens, and passwords should never be in configuration files. The channel framework retrieves credentials from Vault on each send or caches with short TTL (5 min).

3. **WhatsApp requires business verification** — the WhatsApp Business API needs a verified business account, approved message templates, and opt-in from recipients. Plan for this setup time.

4. **Template messages should be pre-approved** for WhatsApp and follow WhatsApp's commerce/business policy. No promotional content in alerts.

5. **Alert rules should be version-controlled** — store alert rule definitions in a Git repository and sync with the Alert Engine. This provides change history, review process, and rollback capability.

6. **The deduplication fingerprint includes labels** to distinguish between different instances (e.g., agent_id). Two agents triggering the same rule produce different fingerprints.

7. **Escalation acknowledgments can come from multiple sources** — Slack button click, Telegram inline keyboard, API call, or dashboard action. All acknowledgment sources update the same central state.

8. **On-call schedules should support overrides** for holidays, sick days, and shift swaps. An on-call member can set an override for their shift.

9. **The Alert Dashboard must show alert statistics** — alerts per day (total, by severity, by component), mean time to acknowledge (MTTA), mean time to resolve (MTTR), top 10 most frequent alerts.

10. **GDPR and privacy compliance**: Notification targets (email, phone number) are personal data. Store in Vault, encrypt at rest, and allow users to manage their notification preferences.
