# Algo IQ Training and Onboarding Documentation

**Document Version:** 1.0
**Last Updated:** 17-Jul-2026
**Classification:** Internal
**Owner:** People Operations / Learning & Development

---

## Table of Contents

1. [New Developer Onboarding Plan](#1-new-developer-onboarding-plan)
2. [New Operations Team Member Onboarding](#2-new-operations-team-member-onboarding)
3. [Product Training Modules](#3-product-training-modules)
4. [Role-Specific Training Paths](#4-role-specific-training-paths)
5. [Training Materials Checklist](#5-training-materials-checklist)
6. [Knowledge Assessment](#6-knowledge-assessment)
7. [Mentorship Program](#7-mentorship-program)
8. [Continuous Learning Resources](#8-continuous-learning-resources)

---

## 1. New Developer Onboarding Plan

### 1.1 Week 1: Foundation

| Day | Activity | Duration | Owner | Deliverable |
|-----|----------|----------|-------|-------------|
| Mon | Welcome & HR Orientation | 2 hours | HR | Signed documents |
| Mon | IT Setup: laptop, accounts, VPN, IDE, tools | 3 hours | IT Support | Fully configured dev environment |
| Mon | Team introduction & buddy assignment | 1 hour | Engineering Manager | Buddy assigned |
| Tue | Narad Platform Overview (architecture, components) | 2 hours | Senior Engineer | Architecture diagram understanding |
| Tue | Development Environment Setup (local K8s, Docker, tools) | 4 hours | Buddy | Running local Narad instance |
| Wed | Codebase Walkthrough (repository structure, coding standards) | 3 hours | Senior Engineer | Understood codebase layout |
| Wed | First Bug Fix: documentation typo or simple label change | 3 hours | Buddy | First PR submitted |
| Thu | Narad Security Training (mTLS, SPIRE, RBAC, certificates) | 2 hours | Security Engineer | Security fundamentals understood |
| Thu | Agent & Tunnel Deep Dive | 3 hours | Senior Engineer | Understand agent-tunnel-NCC flow |
| Fri | Algo IQ Ecosystem Introduction (TalkDelta, Ganesh, Surya) | 2 hours | Product Manager | Product landscape understood |
| Fri | Team Lunch & Week 1 Retrospective | 2 hours | Engineering Manager | Feedback collected |

**Week 1 Goals:**
- [ ] Development environment fully functional
- [ ] First PR merged
- [ ] Understand the Narad architecture at a high level
- [ ] Meet all team members
- [ ] Understand the development workflow (Git, CI/CD, code review)

### 1.2 Week 2: Technical Depth

| Day | Activity | Duration | Owner | Deliverable |
|-----|----------|----------|-------|-------------|
| Mon | API Design & gRPC Training | 2 hours | Senior Engineer | Understand protobuf and gRPC patterns |
| Mon | Database Schema & Data Flow | 2 hours | Senior Engineer | Understand data models |
| Mon | First Feature Implementation (small, guided) | 4 hours | Buddy | Feature PR in review |
| Tue | Testing Framework & Practices (unit, integration, e2e) | 2 hours | QA Engineer | Understand testing pyramid |
| Tue | CI/CD Pipeline Walkthrough | 1 hour | DevOps Engineer | Understand build/deploy flow |
| Tue | Continue Feature Work | 3 hours | Buddy | Code progress |
| Wed | Monitoring & Observability (Prometheus, Grafana, Loki, Tempo) | 2 hours | SRE Engineer | Understand monitoring stack |
| Wed | Logging Standards & Debugging Techniques | 2 hours | Senior Engineer | Can debug independently |
| Wed | Feature Work Continued | 2 hours | Buddy | Code progress |
| Thu | Security Deep Dive (RBAC implementation, OPA policies) | 2 hours | Security Engineer | Understand authorization model |
| Thu | Code Review Practice (review others' PRs) | 2 hours | Senior Engineer | Reviewed 2 PRs |
| Thu | Feature Work Continued | 2 hours | Buddy | Code progress |
| Fri | Algo IQ Codebase Introduction (TalkDelta strategies, Ganesh RMS) | 3 hours | Algo IQ Lead | Understand algo trading codebase |
| Fri | Week 2 Retrospective & Goal Setting | 1 hour | Engineering Manager | Week 3 goals set |

**Week 2 Goals:**
- [ ] First feature PR reviewed and ready to merge
- [ ] Can navigate codebase independently
- [ ] Understanding of testing and CI/CD
- [ ] Participated in at least 2 code reviews
- [ ] Can set up and use monitoring tools

### 1.3 Week 3: Independence

| Day | Activity | Duration | Owner | Deliverable |
|-----|----------|----------|-------|-------------|
| Mon | Own Feature Assignment (medium complexity) | Full day | Buddy (light support) | Feature design doc |
| Tue | Implementation | Full day | Self-directed | Implementation started |
| Wed | Mid-week Check-in | 30 min | Engineering Manager | Progress review |
| Wed | Implementation + Unit Tests | Full day | Self-directed | Tests passing |
| Thu | Integration Testing & PR Submission | Full day | Self-directed | PR submitted |
| Fri | Bug Fix from Backlog (independent) | 4 hours | Self-directed | Bug fix PR |
| Fri | On-Call Process & Incident Response Training | 2 hours | SRE Engineer | Understand on-call responsibilities |
| Fri | Week 3 Retrospective | 1 hour | Engineering Manager | Readiness assessment |

**Week 3 Goals:**
- [ ] Completed medium-complexity feature independently
- [ ] All tests written and passing
- [ ] Understanding of on-call process
- [ ] Comfortable with debugging and troubleshooting

### 1.4 Week 4: Production Readiness

| Day | Activity | Duration | Owner | Deliverable |
|-----|----------|----------|-------|-------------|
| Mon | Performance & Optimization Training | 2 hours | Senior Engineer | Understand profiling tools |
| Mon | Own Feature Assignment (complex, with reviews) | 4 hours | Self-directed | Feature progress |
| Tue | Feature Implementation | Full day | Self-directed | Feature code complete |
| Wed | Code Review, Refinement, Testing | Full day | Self-directed + Buddy | PR ready for merge |
| Thu | Documentation Contribution (write/update docs) | 4 hours | Self-directed | Docs PR merged |
| Thu | Production Deployment Observation | 2 hours | DevOps + Buddy | Observed deployment process |
| Fri | Onboarding Completion Review | 1 hour | Engineering Manager + Buddy | Assessment complete |
| Fri | 30-Day Plan Discussion & Team Celebration | 2 hours | Team | Celebration |

**Week 4 Goals:**
- [ ] Complex feature delivered to production
- [ ] Documentation contribution merged
- [ ] Ready for independent work
- [ ] 30-60-90 day plan established
- [ ] All onboarding checklist items complete

---

## 2. New Operations Team Member Onboarding

### 2.1 Week 1-2: Operations Onboarding Plan

| Week | Focus Areas | Key Activities |
|------|------------|----------------|
| Week 1 | Platform Fundamentals | Narad architecture overview; NCC/SSOC navigation; agent lifecycle; tunnel operations; monitoring dashboards (Grafana); alert management (PagerDuty) |
| Week 2 | Operations Procedures | Incident management process; runbook walkthrough; diagnostic commands; escalation procedures; backup and restore; certificate management; user/role administration |
| Week 3 | Hands-On Operations | Shadow on-call rotation; handle tier-2 support tickets; perform agent registration/deregistration; manage tunnel lifecycle; review audit logs; generate reports |
| Week 4 | Independent Operations | Handle on-call independently (with backup); incident response drill; documentation contribution; operational runbook update; knowledge transfer session |

### 2.2 Operations-Specific Training Modules

| Module | Content | Duration |
|--------|---------|----------|
| Platform Monitoring | Grafana dashboards, Prometheus metrics, alert configuration, Loki log querying | 4 hours |
| Incident Management | SEV classification, war room procedures, communication templates, post-incident review | 3 hours |
| Agent & Tunnel Operations | Agent registration, tunnel creation, diagnostic commands, common issues | 4 hours |
| Certificate Lifecycle | Certificate monitoring, manual renewal, emergency revocation, SPIRE operations | 3 hours |
| Backup & Restore | Backup procedures, restore testing, disaster recovery | 2 hours |
| Security Operations | Audit log review, RBAC administration, security event monitoring | 3 hours |
| Algo IQ Operations | Strategy monitoring, risk limit management, OTR monitoring, broker connectivity | 4 hours |

---

## 3. Product Training Modules

### 3.1 Narad Platform (All Roles)

**Module NAR-101: Narad Fundamentals**

| Topic | Content | Duration | Format |
|-------|---------|----------|--------|
| What is Narad? | Platform overview, use cases, key concepts | 45 min | Video + Slides |
| Architecture Overview | Control plane, data plane, component relationships | 60 min | Interactive diagram walkthrough |
| Key Concepts | Agent, Tunnel, NCC, SSOC, Service Discovery | 45 min | Demo + Q&A |
| Security Model | Zero Trust, mTLS, RBAC, certificates | 60 min | Whiteboard session |
| Getting Started | CLI setup, first login, basic commands | 30 min | Hands-on lab |

**Module NAR-201: Agent Management**

| Topic | Content | Duration | Format |
|-------|---------|----------|--------|
| Agent Architecture | Agent internals, SPIRE integration, service proxy | 45 min | Technical deep dive |
| Agent Lifecycle | Registration, heartbeat, configuration, upgrade, deregistration | 60 min | Demo + Lab |
| Agent Diagnostics | Health checks, log analysis, metrics interpretation | 45 min | Troubleshooting lab |
| Agent Security | SVID lifecycle, node attestation, bootstrap tokens | 45 min | Whiteboard + Lab |

**Module NAR-301: Tunnel & Connectivity**

| Topic | Content | Duration | Format |
|-------|---------|----------|--------|
| Tunnel Architecture | Tunnel gateway, multiplexing, routing, channels | 45 min | Technical deep dive |
| Tunnel Operations | Creation, configuration, monitoring, debugging | 60 min | Hands-on lab |
| Tunnel Performance | Latency optimization, bandwidth management, scaling | 45 min | Case studies |
| Tunnel Troubleshooting | Common issues, diagnostic commands, resolution patterns | 45 min | Troubleshooting lab |

### 3.2 TalkDelta (Developers + Operations)

**Module TD-101: TalkDelta Fundamentals**

| Topic | Content | Duration | Format |
|-------|---------|----------|--------|
| Product Overview | What is TalkDelta? Strategy types, markets supported | 45 min | Presentation |
| Strategy Builder | Visual strategy builder, Python SDK, parameters | 90 min | Hands-on lab |
| Backtesting | Historical data, backtest configuration, results analysis | 60 min | Lab |
| Paper Trading | Simulation setup, monitoring, results analysis | 45 min | Lab |
| Live Deployment | Approval workflow, deployment process, monitoring | 60 min | Demo + Lab |

**Module TD-201: TalkDelta Advanced**

| Topic | Content | Duration | Format |
|-------|---------|----------|--------|
| Options Strategies | Greeks-based strategies, multi-leg options | 90 min | Advanced lab |
| Custom Indicators | Creating custom technical indicators | 60 min | Lab |
| Performance Optimization | Latency reduction, efficient order placement | 45 min | Technical deep dive |
| Strategy Debugging | Debugging strategies in paper/live mode | 60 min | Troubleshooting lab |

### 3.3 Ganesh (Risk + Compliance + Operations)

**Module GN-101: Ganesh Risk Management**

| Topic | Content | Duration | Format |
|-------|---------|----------|--------|
| Risk Management Overview | Pre-trade vs post-trade risk, risk hierarchy | 45 min | Presentation |
| Risk Parameters | Position limits, loss limits, drawdown limits, price bands | 60 min | Configuration lab |
| RMS Configuration | Setting up risk profiles, strategy-level vs client-level | 45 min | Lab |
| Risk Monitoring | Real-time dashboards, alerts, risk reports | 45 min | Demo + Lab |
| Circuit Breakers | Kill switch, automatic risk reduction, emergency procedures | 30 min | Demo |

**Module GN-201: Ganesh Compliance**

| Topic | Content | Duration | Format |
|-------|---------|----------|--------|
| Audit Trail | Event logging, integrity verification, export | 45 min | Demo |
| OTR Monitoring | Order-to-trade ratio tracking, alerts, reporting | 30 min | Demo |
| Regulatory Reporting | SEBI reports, exchange filings, compliance dashboards | 60 min | Hands-on lab |
| Incident Response | Risk incident procedures, escalation, post-incident review | 45 min | Role-play exercise |

### 3.4 Surya (All Roles)

**Module SY-101: Surya Analytics**

| Topic | Content | Duration | Format |
|-------|---------|----------|--------|
| Surya Overview | Analytics capabilities, dashboards, reports | 30 min | Demo |
| Performance Analytics | P&L, drawdowns, Sharpe ratio, win rate | 45 min | Lab |
| Portfolio Analytics | Portfolio-level views, correlation, exposure | 45 min | Lab |
| Custom Reports | Report builder, scheduled reports, export | 30 min | Lab |

---

## 4. Role-Specific Training Paths

### 4.1 Software Engineer (Backend)

```
Required Modules:
  NAR-101, NAR-201, NAR-301  (Narad Platform)
  TD-101, TD-201              (TalkDelta)
  GN-101                      (Ganesh basics)
  SY-101                      (Surya basics)

Additional:
  Go/Python advanced training
  gRPC & Protobuf deep dive
  PostgreSQL performance
  Distributed systems patterns
  Security secure coding

Timeline: 4 weeks onboarding + continuous
```

### 4.2 Software Engineer (Frontend)

```
Required Modules:
  NAR-101                     (Narad Platform)
  TD-101                      (TalkDelta)
  SY-101                      (Surya dashboards)

Additional:
  React/TypeScript advanced
  UI/UX design system
  API integration patterns
  Performance optimization
  Accessibility standards

Timeline: 3 weeks onboarding + continuous
```

### 4.3 DevOps / SRE Engineer

```
Required Modules:
  NAR-101, NAR-201, NAR-301  (Narad Platform)
  GN-101                      (Ganesh basics)

Additional:
  Kubernetes advanced
  Terraform & IaC
  CI/CD pipeline design
  Monitoring & observability (Prometheus, Grafana, Loki, Tempo)
  Incident management
  Security operations

Timeline: 4 weeks onboarding + continuous
```

### 4.4 QA Engineer

```
Required Modules:
  NAR-101, NAR-201            (Narad Platform)
  TD-101                      (TalkDelta)
  GN-101                      (Ganesh)

Additional:
  Test automation frameworks
  Performance testing (k6, JMeter)
  Chaos engineering
  API testing (Postman, gRPC)
  Security testing basics

Timeline: 3 weeks onboarding + continuous
```

### 4.5 Product Manager

```
Required Modules:
  NAR-101                     (Narad Platform)
  TD-101                      (TalkDelta)
  GN-101                      (Ganesh)
  SY-101                      (Surya)

Additional:
  Product analytics
  User research methods
  Roadmap management
  Competitive analysis
  Algo trading domain knowledge

Timeline: 3 weeks onboarding + continuous
```

### 4.6 Compliance Officer

```
Required Modules:
  GN-101, GN-201              (Ganesh full)
  SY-101                      (Surya)

Additional:
  SEBI regulations deep dive
  Exchange rulebooks (NSE, BSE, MCX)
  Anti-money laundering (PMLA)
  Data privacy (DPDP Act)
  Audit procedures

Timeline: 3 weeks onboarding + continuous
```

### 4.7 Operations / NOC Engineer

```
Required Modules:
  NAR-101, NAR-201, NAR-301  (Narad Platform full)
  GN-101                      (Ganesh basics)
  SY-101                      (Surya basics)

Additional:
  System monitoring
  Incident management certification
  ITIL foundation
  Network troubleshooting
  Database administration basics

Timeline: 4 weeks onboarding + continuous
```

### 4.8 Sales / Business Development

```
Required Modules:
  NAR-101                     (Narad Platform)
  TD-101                      (TalkDelta)
  SY-101                      (Surya dashboards)

Additional:
  Algo trading market landscape
  Competitive positioning
  Sales methodology
  Product demo certification
  Regulatory overview (for client conversations)

Timeline: 2 weeks onboarding + continuous
```

---

## 5. Training Materials Checklist

### 5.1 Documentation

- [ ] Narad Platform Architecture document (09_Architecture)
- [ ] Narad Security Architecture (10_Security)
- [ ] API Reference documentation (07_APIs)
- [ ] CLI Quick Reference (13_Help/QuickReference.md)
- [ ] Glossary of Terms (13_Help/Glossary.md)
- [ ] Common Issues & Troubleshooting (15_Troubleshooting)
- [ ] Diagnostic Commands Reference (15_Troubleshooting/DiagnosticCommands.md)
- [ ] Algo IQ Compliance Documentation (21_AlgoIQ_Ecosystem)
- [ ] Developer Guide (16_DeveloperGuide)
- [ ] User Guide (18_UserGuide)
- [ ] Admin Guide (17_AdminGuide)

### 5.2 Video Library

- [ ] Narad Architecture Overview (45 min)
- [ ] Agent & Tunnel Operations Demo (30 min)
- [ ] Security Model Deep Dive (40 min)
- [ ] TalkDelta Strategy Building (60 min)
- [ ] Ganesh Risk Management (45 min)
- [ ] Surya Analytics Dashboard Tour (25 min)
- [ ] Incident Response Walkthrough (30 min)
- [ ] CLI & API Quick Start (20 min)
- [ ] Debugging & Profiling Techniques (35 min)
- [ ] CI/CD Pipeline Overview (25 min)

### 5.3 Hands-On Lab Environments

- [ ] Local Narad Sandbox (Docker Compose, all components)
- [ ] TalkDelta Strategy Sandbox (backtest + paper trading)
- [ ] Ganesh RMS Sandbox (risk parameter configuration)
- [ ] Monitoring Sandbox (Grafana + Prometheus + Loki)
- [ ] Incident Response Simulator

### 5.4 Assessment Tools

- [ ] Role-specific knowledge assessments (see Section 6)
- [ ] Product certification exams
- [ ] Debugging challenge exercises
- [ ] Incident response drills
- [ ] Code review exercises

---

## 6. Knowledge Assessment

### 6.1 Assessment Framework

| Level | Description | Pass Criteria |
|-------|-------------|---------------|
| L1: Awareness | Can describe concepts at a high level | 70% on multiple choice |
| L2: Understanding | Can explain details and relationships | 80% on written + practical |
| L3: Application | Can perform tasks independently | 90% on practical + scenario |
| L4: Expertise | Can teach others and solve novel problems | 100% on practical + teaching |

### 6.2 Narad Platform Assessment (Sample Questions)

**L1 Awareness Questions:**

1. What are the main components of the Narad control plane?
2. What is the difference between NCC and SSOC?
3. What authentication method is used for agent-to-NCC communication?
4. What is a tunnel in Narad?
5. What is the purpose of SPIRE in the Narad architecture?

**L2 Understanding Questions:**

1. Explain the agent registration flow from bootstrap token to SVID issuance.
2. Describe the RBAC model and list the standard roles.
3. What happens when a tunnel fails to establish? What diagnostic steps would you take?
4. Explain how certificate rotation works for agent SVIDs vs server certificates.
5. How does Narad implement Zero Trust Architecture?

**L3 Application Scenarios:**

1. An agent has gone offline in production. Walk through your diagnostic and resolution process.
2. A developer needs access to deploy services in staging. Configure the appropriate RBAC settings.
3. A certificate on the NCC server is about to expire. Execute the manual renewal procedure.
4. Design a new tunnel configuration for a high-throughput database replication use case.
5. Configure monitoring alerts for agent heartbeat failures.

### 6.3 TalkDelta Assessment

**L1 Awareness:**
1. What are the stages a strategy goes through before live deployment?
2. What is the difference between backtesting and paper trading?
3. What types of orders can TalkDelta strategies place?

**L2 Understanding:**
1. Write a simple moving average crossover strategy using the TalkDelta Python SDK.
2. Explain how risk checks are integrated into the order flow.
3. Interpret a backtest report and identify potential overfitting concerns.

**L3 Application:**
1. Deploy a strategy from creation through to paper trading.
2. Debug a strategy that is generating unexpected orders in paper trading mode.
3. Configure risk parameters for a high-frequency options strategy.

### 6.4 Ganesh Assessment

**L1 Awareness:**
1. What are the key risk parameters managed by Ganesh?
2. What is the order-to-trade ratio and why is it monitored?
3. What triggers a circuit breaker in Ganesh?

**L2 Understanding:**
1. Configure a risk profile for a new client with specific position and loss limits.
2. Analyze an OTR report and identify concerning patterns.
3. Explain the audit trail architecture and how integrity is maintained.

**L3 Application:**
1. Investigate a risk limit breach and determine root cause.
2. Generate a compliance report for SEBI submission.
3. Respond to a circuit breaker activation during market volatility.

---

## 7. Mentorship Program

### 7.1 Program Structure

| Element | Description |
|---------|-------------|
| **Duration** | First 90 days (formal), ongoing (informal) |
| **Buddy Assignment** | Assigned on Day 1; from same or closely related team |
| **Meeting Cadence** | Daily (Week 1), every other day (Week 2-3), weekly (Week 4+), ad-hoc thereafter |
| **Buddy Responsibilities** | Code reviews, answering questions, pair programming, culture integration, first PR guidance |
| **Manager Check-ins** | Weekly 1:1 throughout onboarding; Monthly thereafter |

### 7.2 Buddy Selection Criteria

- Tenure: minimum 6 months in the team
- Technical competence: strong understanding of Narad/related systems
- Communication skills: patient, clear, approachable
- Availability: can dedicate 25% of time in Week 1, 15% in Week 2-3, 5% in Week 4+
- Volunteered: enthusiastic about helping new team members

### 7.3 Buddy Checklist

**Week 1:**
- [ ] Set up daily check-in calls
- [ ] Help with dev environment setup
- [ ] Walk through repository structure
- [ ] Review first PR
- [ ] Introduce to team communication channels

**Week 2:**
- [ ] Pair program on first feature
- [ ] Explain code review standards
- [ ] Walk through CI/CD pipeline
- [ ] Review second feature PR

**Week 3:**
- [ ] Reduce to every-other-day check-ins
- [ ] Review code independently (provide feedback)
- [ ] Help navigate complex code paths

**Week 4:**
- [ ] Reduce to weekly check-ins
- [ ] Ensure documentation contribution
- [ ] Provide 30-day feedback to manager
- [ ] Transition to informal mentorship

### 7.4 Mentor Development

- Mentors receive "How to Mentor" training (2 hours)
- Quarterly mentor meetup to share experiences
- Mentorship acknowledged in performance reviews
- Mentor library: collection of past scenarios and approaches

---

## 8. Continuous Learning Resources

### 8.1 Internal Resources

| Resource | Description | Access |
|----------|-------------|--------|
| Narad Wiki | Technical documentation, architecture decisions, runbooks | Internal wiki |
| Architecture Decision Records (ADRs) | Record of all significant architecture decisions | Git repository |
| Post-Incident Reviews | Learnings from past incidents | Shared drive |
| Lunch & Learn Sessions | Bi-weekly technical presentations | Calendar invite |
| Tech Talks Library | Recorded technical presentations | Internal video platform |
| Code Review Guidelines | Standards and best practices for code reviews | Developer Guide |
| Design Review Templates | Templates for proposing and reviewing technical designs | Git repository |

### 8.2 External Resources

| Resource | Description | Recommended For |
|----------|-------------|-----------------|
| Go Documentation | Official Go language docs | Backend Developers |
| gRPC Documentation | gRPC concepts and best practices | Backend Developers |
| Kubernetes Documentation | K8s concepts and API reference | DevOps / SRE |
| SPIFFE/SPIRE Documentation | Identity management concepts | Security / Backend |
| HashiCorp Vault Learn | Vault tutorials and guides | Security / DevOps |
| Prometheus Documentation | Monitoring and alerting | DevOps / SRE |
| React Documentation | Frontend development | Frontend Developers |
| SEBI Website | Regulatory circulars and guidelines | Compliance |
| NSE/BSE Member Resources | Exchange-specific documentation | Compliance / Operations |
| OWASP Top 10 | Web application security | All Developers |

### 8.3 Certifications

| Certification | Role | Provider | Reimbursement |
|--------------|------|----------|--------------|
| CKA (Certified Kubernetes Administrator) | DevOps / SRE | CNCF | 100% |
| CKS (Certified Kubernetes Security Specialist) | Security / DevOps | CNCF | 100% |
| HashiCorp Vault Associate | Security / DevOps | HashiCorp | 100% |
| AWS Solutions Architect | DevOps / SRE | AWS | 50% |
| Google Professional Cloud Architect | DevOps / SRE | GCP | 50% |
| CISSP | Security | ISC2 | 50% |
| CISA | Compliance / Audit | ISACA | 100% |
| NISM Series VIII | Compliance / Operations | NSE | 100% |
| ITIL Foundation | Operations | Axelos | 100% |
| React Certification | Frontend | Various | Up to INR 20,000 |

### 8.4 Conference & Event Attendance

| Event | Frequency | Relevant For | Attendance Policy |
|-------|-----------|-------------|-------------------|
| KubeCon + CloudNativeCon | Annual | DevOps, SRE, Backend | 2-3 engineers per year |
| GopherCon / PyCon | Annual | Backend Developers | 1-2 engineers per year |
| React Conf / JSConf | Annual | Frontend Developers | 1-2 engineers per year |
| AWS re:Invent / GCP Next | Annual | DevOps, SRE | 1 engineer per year |
| NSE/BSE Technology Symposium | Annual | Compliance, Operations | 1-2 team members |
| Local Meetups | Monthly | All roles | Encouraged (time-off provided) |

### 8.5 Learning Pathway Timeline

```
Month 1-3:   Onboarding + Core platform fundamentals
Month 3-6:   Deep dive into primary product area
Month 6-9:   Cross-training on secondary product area
Month 9-12:  Advanced topics, mentorship of others
Month 12+:   Specialization, certifications, conference attendance
```

### 8.6 Book & Reading List

| Title | Topic | Recommended For |
|-------|-------|-----------------|
| Designing Data-Intensive Applications (Kleppmann) | Distributed Systems | Backend, SRE |
| Site Reliability Engineering (Google) | SRE Practices | SRE, DevOps |
| Kubernetes Up & Running | Kubernetes | DevOps, SRE |
| Clean Code (Martin) | Software Engineering | All Developers |
| The Phoenix Project | DevOps Culture | All Technical Roles |
| Security Engineering (Anderson) | Security | Security Engineers |
| Option Volatility & Pricing (Natenberg) | Options Trading | Algo IQ Developers |

---

## Appendix A: Onboarding Checklist Summary

### Pre-Start (HR + IT)
- [ ] Offer letter signed
- [ ] Background check completed
- [ ] Laptop provisioned with required software
- [ ] Accounts created: Email, SSO, GitHub, Slack, Jira, PagerDuty
- [ ] VPN access configured
- [ ] Buddy assigned and notified
- [ ] Week 1 schedule shared

### Week 1
- [ ] HR orientation completed
- [ ] Dev environment set up
- [ ] Team introduction
- [ ] First PR merged
- [ ] Platform architecture understood

### Week 2
- [ ] First feature in progress
- [ ] Participated in code reviews
- [ ] Testing and CI/CD understood
- [ ] Monitoring tools accessible

### Week 3
- [ ] Independent feature work
- [ ] Bug fix completed
- [ ] On-call process understood

### Week 4
- [ ] Complex feature delivered
- [ ] Documentation contributed
- [ ] 30-day plan established
- [ ] All assessments passed

---

**Document Maintainer:** People Operations / Learning & Development
**Review Cycle:** Semi-annual
**Next Review:** January 2027
