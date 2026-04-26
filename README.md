# im-core

> A workflow-agnostic incident management engine. Configurable, extensible, and company-neutral by design.

[![Go Version](https://img.shields.io/badge/go-1.26-00ADD8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)
[![pipeline status](https://prod-gitlab.sprinklr.com/sre/incident-manager/im-core/badges/main/pipeline.svg)](https://prod-gitlab.sprinklr.com/sre/incident-manager/im-core/-/pipelines)
[![Go Report](https://img.shields.io/badge/go%20report-A+-brightgreen)](https://prod-gitlab.sprinklr.com/sre/incident-manager/im-core)

---

## What this is

**im-core** is the engine layer of an incident management platform. It handles the full lifecycle of an incident — creation, state transitions, governance, timing capture, audit logging, and notifications — driven entirely by a YAML config file.

im-core does not know that Sprinklr exists. It does not know about Teams, CRM, or AI. It knows about incidents, states, transitions, rules, timing, and events. Everything company-specific is injected through a plugin system.

This repository is a **monorepo** containing two Go modules and their shared tooling:

| Module | Path | Description |
|---|---|---|
| `github.com/sprinklr/im-core` | `im-core/` | The open-core engine |
| `github.com/sprinklr/sprinklr-im` | `sprinklr-im/` | Sprinklr's product layer on top |

---

## Table of Contents

- [im-core: The Engine](#im-core-the-engine)
  - [Philosophy](#philosophy)
  - [Workflow Config](#workflow-config)
  - [State Machine](#state-machine)
  - [Plugin Architecture](#plugin-architecture)
  - [Plugin Contracts](#plugin-contracts)
- [sprinklr-im: The Product](#sprinklr-im-the-product)
  - [What It Adds](#what-it-adds)
  - [How It Wires In](#how-it-wires-in)
- [Repository Layout](#repository-layout)
- [Getting Started](#getting-started)
- [Contributing](#contributing)
- [License](#license)

---

## im-core: The Engine

### Philosophy

The core design principle: **the engine knows nothing about your company's workflow**. Every state name, transition rule, timing label, and governance check is defined in a config file — not in code. im-core is the runtime that executes that config.

This means:
- Changing from a 3-state to a 5-state lifecycle requires editing a YAML file, not shipping code
- Adding a governance rule before closing an incident is config, not a code change
- A company with a different incident lifecycle can run the same engine with their own config

The line between what belongs in im-core and what does not is strict:

```
┌──────────────────────────────────────────────────────┐
│                    sprinklr-im                        │
│                                                       │
│  Teams bridge · AI RCA · CRM notifier                 │
│  Customer history · Advanced analytics                │
│  Sprinklr workflow config                             │
│                                                       │
│  registers plugins ───────────────────────────────┐   │
└───────────────────────────────────────────────────┼───┘
                                                    │
┌───────────────────────────────────────────────────▼───┐
│                     im-core                           │
│                                                       │
│  State machine · Workflow config loader               │
│  Governance engine · Timing capture                   │
│  Event bus · Audit log · Plugin registry              │
│  REST API · CRON scheduler · Default Jira plugin      │
│                                                       │
└───────────────────────────────────────────────────────┘
```

**The rule:** if a feature works the same for every company running incident management, it belongs in im-core. If it requires company-specific data or integrations, it belongs in the layer above.

---

### Workflow Config

Everything about the incident lifecycle is defined in YAML:

```yaml
name: sprinklr_default
initial_state: investigating

states:
  - name: investigating
    label: Investigating
  - name: mitigating
    label: Mitigating
  - name: monitoring
    label: Monitoring
  - name: resolved
    label: Resolved
  - name: closed
    label: Closed
    is_terminal: true

transitions:
  - from: investigating
    to: mitigating
    timing_key: mitigated_at
  - from: monitoring
    to: resolved
    timing_key: resolved_at
  - from: resolved
    to: closed
    rules:
      - type: rca_approved
      - type: stakeholder_assigned
      - type: plugin
        name: crm_account_notified   # calls a registered GovernanceRule plugin

timing_labels:
  detected_at:  "MTTD"
  ack_at:       "MTTA"
  mitigated_at: "MTTM"
  resolved_at:  "MTTR"
```

The loader validates that `initial_state` exists in `states`, that every transition references valid state names, that exactly one terminal state is defined, and that no timing keys are duplicated. Invalid configs are rejected at startup with a clear error — nothing silently wrong at runtime.

The string `"investigating"` does not appear anywhere in engine code. Neither does `"resolved"`, `"MTTR"`, or any other lifecycle concept. They exist only in config.

---

### State Machine

All state changes go through the engine. Nothing updates `current_state` directly in the database.

**Transition execution flow:**

```
TransitionIncident(ctx, incidentID, targetState, userID)
  │
  ├── 1. Load incident → get current_state
  ├── 2. Load WorkflowConfig for this incident
  ├── 3. GetTransition(current, target) → not found → reject: invalid transition
  ├── 4. Run each rule in transition.Rules:
  │       rca_approved        → RCA status == approved
  │       stakeholder_assigned → ≥1 stakeholder assigned
  │       field_required      → named field is non-empty
  │       plugin              → call registered GovernanceRule by name
  │       → any failure → reject with rule name + reason
  │
  ├── 5. BEGIN TRANSACTION
  │       UPDATE incidents SET current_state = target
  │       INSERT INTO incident_audit_log
  │       INSERT INTO incident_timings (if transition.timing_key set)
  │   COMMIT
  │
  └── 6. Emit event: incident.transitioned{id, from, to, user, timestamp}
```

Every transition is atomic. The audit log entry and timing record are written in the same transaction as the state update — partial state is not possible. If an external plugin (e.g. Jira) fails after the commit, the transition is still recorded; plugin failures are best-effort and must not roll back incident state.

---

### Plugin Architecture

im-core exposes a `Server` type with registration methods. Before starting, a consumer calls `Register*` for each capability they want to provide. im-core calls these at the right lifecycle moment — it never imports any implementation.

```go
server := core.NewServer(cfg)

server.RegisterBridgePlugin(myBridgePlugin)        // one
server.RegisterRCAProvider(myRCAProvider)           // one
server.RegisterNotifier(myNotifier)                 // many — called for every event
server.RegisterTicketingPlugin(myTicketingPlugin)   // one
server.RegisterCustomerContextPlugin(myCtxPlugin)   // one
server.RegisterGovernanceRule(myRule)               // many — referenced by name in config

server.AddRoutes(myExtraRoutes)   // add routes on top of im-core's REST API
server.AddWorker(myWorker)        // add CRON workers

server.Run()
```

Everything is optional. im-core ships with a default Jira `TicketingPlugin` and two default workers (`SLAChecker`, `RCAReminder`). If no bridge plugin is registered, bridge functionality is disabled. If no RCA provider is registered, incident closure creates an empty RCA template.

---

### Plugin Contracts

These are the seven extension points. Each is a Go interface in `github.com/sprinklr/im-core/plugins`. Implementing one does not require importing anything from im-core's internals.

#### BridgePlugin
Manages communication bridges (video calls, war rooms, etc.)
```go
type BridgePlugin interface {
    Name() string
    CreateBridge(ctx context.Context, incident *models.Incident) (*models.Bridge, error)
    AddParticipant(ctx context.Context, bridge *models.Bridge, user *models.User) error
    GetBridgeURL(ctx context.Context, bridge *models.Bridge) (string, error)
}
```

#### RCAProvider
Generates the initial RCA draft.
```go
type RCAProvider interface {
    Name() string
    GenerateDraft(ctx context.Context, incident *models.Incident,
        timeline []*models.TimelineEntry, participants []*models.Participant) (*models.RCA, error)
}
```

#### NotifierPlugin
Sends notifications when lifecycle events occur. Multiple notifiers can be registered simultaneously.
```go
type NotifierPlugin interface {
    Name() string
    Notify(ctx context.Context, event Event, incident *models.Incident) error
}
```

#### TicketingPlugin
Keeps an external ticketing system in sync. im-core ships with a default Jira implementation.
```go
type TicketingPlugin interface {
    Name() string
    OnCreated(ctx context.Context, incident *models.Incident) error
    OnTransitioned(ctx context.Context, incident *models.Incident, from, to string) error
    OnTimelineEntry(ctx context.Context, incident *models.Incident, entry *models.TimelineEntry) error
    OnActionItemCreated(ctx context.Context, incident *models.Incident, item *models.ActionItem) error
}
```

#### CustomerContextPlugin
Enriches an incident with customer metadata at creation time.
```go
type CustomerContextPlugin interface {
    Name() string
    EnrichIncident(ctx context.Context, customerID string, incident *models.Incident) (*CustomerContext, error)
}
```

#### GovernanceRule
A custom check that can be referenced by name in any transition's `rules` list.
```go
type GovernanceRule interface {
    Name() string
    Check(ctx context.Context, incident *models.Incident) (passed bool, reason string, err error)
}
```

#### Worker
A scheduled background job. Implement and call `server.AddWorker` to register.
```go
type Worker interface {
    Name() string
    Schedule() string  // cron expression
    Run(ctx context.Context) error
}
```

---

## sprinklr-im: The Product

### What It Adds

`sprinklr-im` is Sprinklr's incident management product, built by importing im-core and registering Sprinklr-specific implementations against each plugin contract.

| Plugin | Implementation | What it does |
|---|---|---|
| `BridgePlugin` | `TeamsBridgePlugin` | Creates Microsoft Teams meetings, manages meeting participants |
| `RCAProvider` | `SprinklrAIRCAProvider` | Calls Sprinklr's internal AI service to generate a structured RCA draft from incident context |
| `NotifierPlugin` | `CRMNotifier` | Notifies CSMs and account owners via Sprinklr's CRM on incident creation and closure |
| `CustomerContextPlugin` | `SprinklrCRMPlugin` | Enriches incidents with customer name, plan type, CSM assignment, and account health from CRM |
| `GovernanceRule` | `CRMAccountNotifiedRule` | Blocks incident closure until the CRM has recorded that the customer account was notified |
| `Worker` | `AISummaryWorker` | Post-resolution: calls AI service to generate a stakeholder summary |
| `Worker` | `CRMSyncWorker` | Nightly: syncs closed incident data back to Sprinklr's CRM |

sprinklr-im also adds Sprinklr-only API routes on top of im-core's REST API:

```
GET  /v1/customers/:id/incidents         ← CSO history for a customer
GET  /v1/customers/:id/incidents/active  ← active incidents affecting a customer
GET  /v1/analytics/trends                ← leadership trend analysis
GET  /v1/analytics/recurring             ← recurring issue pattern detection
```

### How It Wires In

The entire integration surface between im-core and sprinklr-im is `sprinklr-im/cmd/server/main.go`:

```go
func main() {
    server := core.NewServer(cfg)

    // Sprinklr plugins — each implements an im-core interface
    server.RegisterBridgePlugin(teams.NewPlugin(teamsConfig))
    server.RegisterRCAProvider(ai.NewSprinklrProvider(aiConfig))
    server.RegisterNotifier(crm.NewNotifier(crmConfig))
    server.RegisterCustomerContextPlugin(crm.NewContextPlugin(crmConfig))
    server.RegisterGovernanceRule(crm.NewAccountNotifiedRule(crmConfig))

    // Sprinklr-only API routes on top of im-core
    server.AddRoutes(api.CustomerHistoryRoutes(db))
    server.AddRoutes(api.AdvancedAnalyticsRoutes(db))

    // Sprinklr-only CRON workers
    server.AddWorker(workers.NewAISummaryWorker(aiConfig))
    server.AddWorker(workers.NewCRMSyncWorker(crmConfig))

    server.Run()
}
```

im-core never references any of these packages. The dependency is strictly one-directional.

#### Import rules

sprinklr-im may only import these packages from im-core:

```
github.com/sprinklr/im-core/api      ← Server type and registration methods
github.com/sprinklr/im-core/plugins  ← plugin interfaces to implement
github.com/sprinklr/im-core/models   ← shared data structs
```

sprinklr-im must never import `im-core/core`, `im-core/config`, `im-core/workers`, or any `im-core/internal/...` package. Any such import is a bug — raise it in review regardless of whether it compiles.

---

## Repository Layout

```
/
  go.work                              ← Go workspace — resolves both modules locally
  Makefile
  docker-compose.yml

  im-core/                             ← module: github.com/sprinklr/im-core
    go.mod
    cmd/server/                        ← standalone binary (defaults only, dev use)
    config/                            ← workflow config loader and validator (public)
    models/                            ← shared Go structs: Incident, RCA, Timeline, etc. (public)
    plugins/                           ← plugin interface contracts (public)
    api/                               ← REST API spec and server bootstrap (public)
    core/                              ← state machine engine (internal to im-core)
    integrations/jira/                 ← default Jira TicketingPlugin
    workers/                           ← CRON scheduler and default workers
    db/                                ← database migrations
    internal/
      config/                          ← app env config (DB URL, port)
      database/                        ← connection, migration runner, model registry
      engine/                          ← engine initialisation
      handler/                         ← HTTP handlers
      logger/                          ← structured logger
      middleware/                      ← CORS, auth

  sprinklr-im/                         ← module: github.com/sprinklr/sprinklr-im
    go.mod
    cmd/server/                        ← Sprinklr production binary
    config/sprinklr_workflow.yaml      ← Sprinklr's incident lifecycle definition
    plugins/
      teams/                           ← BridgePlugin: Microsoft Teams
      ai/                              ← RCAProvider: Sprinklr AI
      crm/                             ← NotifierPlugin + CustomerContextPlugin + GovernanceRule
    api/                               ← Sprinklr-only HTTP routes
    workers/                           ← AISummaryWorker, CRMSyncWorker
    db/                                ← Sprinklr-only migrations
```

---

## Getting Started

### Prerequisites

- Go 1.26+ (the workspace uses Go toolchain management — run `go version` to verify)
- PostgreSQL 15+
- Docker (for the local database)

### Local setup

```bash
# 1. Start the database
docker-compose up -d

# 2. Copy and configure environment
cp .env.example .env
# edit .env: DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME, APP_PORT

# 3. Build and run im-core standalone
cd im-core
go run cmd/server/main.go
```

The server starts on `APP_PORT` (default `8080`). Health probe at `GET /healthz`.

### Running tests

```bash
# From repo root — runs tests across the full workspace
go test ./im-core/...

# With race detector
go test -race ./im-core/...
```

### Environment variables

| Variable | Description | Default |
|---|---|---|
| `APP_PORT` | HTTP listen port | `8080` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | — |
| `DB_PASSWORD` | Database password | — |
| `DB_NAME` | Database name | — |
| `DB_SSLMODE` | SSL mode | `disable` |

---

## Contributing

im-core follows the open-core model. Contributions to the engine, plugin contracts, default integrations, and documentation are welcome.

**Before opening a merge request:**

1. All state changes must go through the engine — never write `current_state` directly to the database
2. No hardcoded lifecycle state names in engine code (`"investigating"`, `"resolved"`, etc. belong only in config files and test fixtures)
3. No business logic in HTTP handlers — handlers validate input and call the engine, nothing more
4. Plugin interfaces are a public API — changes to method signatures are breaking changes and require a version bump
5. The Jira plugin (and all external integrations) must not block incident state transitions on failure
6. sprinklr-im must never import im-core internals — see [Import rules](#import-rules)

Run tests and the linter before submitting:

```bash
go test ./im-core/...
go vet ./im-core/...
```

---

## License

im-core is licensed under the [Apache License 2.0](LICENSE).

```
Copyright 2024 Sprinklr Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0
```

`sprinklr-im` is proprietary software. © Sprinklr Inc. All rights reserved.
