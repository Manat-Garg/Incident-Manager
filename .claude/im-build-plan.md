# Incident Manager — Build Plan & Architecture

## What we are building

A production-grade Incident Manager for Sprinklr, built end-to-end. The system handles Critical System Outages (CSOs) from creation through closure and reporting.

The architecture draws a deliberate internal line between two layers:

- **im-core** — the engine. Workflow-agnostic, company-agnostic, configurable. Will be open-sourced.
- **sprinklr-im** — the product. Imports im-core and extends it with Sprinklr-specific integrations, AI capabilities, and customer data.
- **im-core-ui** — single UI package (`@im/ui`) for the dev phase. Contains both base components and Sprinklr-specific pages. UI split decision deferred until im-core open-source extraction.

The goal during this build is to make that line real and enforced — not aspirational. Every feature decision must be placed on the correct side of it.

---

## The line between core and Sprinklr

```
┌─────────────────────────────────────────────────────┐
│                   sprinklr-im                       │
│                                                     │
│  Teams bridge · AI RCA · CRM integration            │
│  Customer history · Advanced analytics              │
│  Sprinklr-specific workflow config                  │
│                                                     │
│  registers plugins ──────────────────────────────┐  │
└──────────────────────────────────────────────────┼──┘
                                                   │
┌──────────────────────────────────────────────────▼──┐
│                    im-core                          │
│                                                     │
│  State machine · Workflow config loader             │
│  Governance engine · Timing capture                 │
│  Event bus · Audit log · Plugin registry            │
│  REST API · CRON scheduler · Default Jira plugin    │
│                                                     │
└─────────────────────────────────────────────────────┘
```

**The rule:** if a feature works the same for every company running incident management, it belongs in im-core. If it requires Sprinklr data, Sprinklr integrations, or Sprinklr business logic, it belongs in sprinklr-im.

---

## Repository structure

Everything lives in a single git repository during the design and development phase. Go modules are kept separate so the boundary is real and enforceable — but there is no publishing overhead while things are changing frequently.

```
/                              ← single git repository
  go.work                      ← Go workspace: resolves modules locally, never committed to CI
  .claude/                     ← Claude Code review instructions and design docs
  docs/                        ← architecture decisions, contracts, build plans (these files)

  im-core/                     ← Go module: github.com/sprinklr/im-core
    go.mod
    core/                      ← engine: state machine, governance, timing, events
    config/                    ← workflow config loader and validator
    plugins/                   ← plugin interfaces (contracts only, no implementations)
    integrations/
      jira/                    ← default Jira plugin (ships with core)
    api/                       ← REST handlers, router, server bootstrap
    workers/                   ← scheduler + default workers
    cmd/server/                ← runnable binary with defaults only
    db/                        ← migrations

  sprinklr-im/                 ← Go module: github.com/sprinklr/sprinklr-im
    go.mod
    cmd/server/
      main.go                  ← Sprinklr entry point: registers all plugins, starts server
    plugins/
      teams/                   ← Teams bridge plugin
      ai/                      ← AI RCA generation plugin
      crm/                     ← CRM notifier + customer context plugin
    api/
      customer_history.go      ← Sprinklr-only routes added on top of core
      analytics.go
    workers/
      ai_summary.go            ← Sprinklr-only CRON workers
      crm_sync.go
    config/
      sprinklr_workflow.yaml   ← Sprinklr's lifecycle config
    db/                        ← Sprinklr-only migrations (registered via RegisterModels)

  im-core-ui/                  ← single UI package (npm: @im/ui) for the dev phase
    src/
      components/              ← base components: CSOForm, Timeline, RCAPage, etc.
      pages/
        CustomerDetail/        ← Sprinklr-specific page, lives here for now
        AdvancedAnalytics/     ← Sprinklr-specific page, lives here for now
      hooks/                   ← data fetching hooks
      types/                   ← TypeScript types mirroring Go models
```

---

## Import rules

These rules apply regardless of monorepo or split-repo layout. They define the enforced boundary between im-core and sprinklr-im.

**sprinklr-im may only import these packages from im-core:**

```
github.com/sprinklr/im-core/api      ← Server type, registration methods
github.com/sprinklr/im-core/plugins  ← plugin interfaces to implement
github.com/sprinklr/im-core/models   ← shared data structs
```

**sprinklr-im must never import:**

```
github.com/sprinklr/im-core/core     ← internal engine — not a public API
github.com/sprinklr/im-core/config   ← internal config loader
github.com/sprinklr/im-core/workers  ← internal scheduler
```

If a sprinklr-im file imports any im-core package not on the allowed list, it is a bug. Raise it in review regardless of whether it compiles.

**im-core must never import sprinklr-im at all.** Any reference in the other direction breaks the open-core model entirely.

---

## go.work setup

The `go.work` file at the repo root allows sprinklr-im to depend on im-core locally without publishing:

```
go 1.22

use (
    ./im-core
    ./sprinklr-im
)
```

`go.work` is committed to the repo so all contributors get the same local resolution. It is excluded from production builds and CI artifact publishing — CI builds sprinklr-im against a pinned im-core version in `go.mod` to verify the published boundary works.

---

---

# Part 1: im-core — Full Outline

## What im-core does

im-core is a workflow engine for incidents. It does not know that Sprinklr exists. It does not know about Teams, CRM, or AI. It knows about incidents, states, transitions, rules, timing, and events.

Given a workflow config file, im-core:
- Creates and manages incident records
- Moves incidents through states defined in the config
- Enforces governance rules before allowing transitions
- Captures timing measurements at transitions defined in the config
- Writes an immutable audit log of every state change
- Fires typed events after every transition so plugins can react
- Exposes a REST API over all of the above
- Runs a CRON scheduler for background jobs

Nothing in im-core is hardcoded to a specific lifecycle. "Investigating", "Resolved", "MTTD" — none of these exist in engine code. They exist in config.

---

## im-core internal packages

### `config/` — Workflow config loader

Reads and validates a YAML or JSON workflow config. Returns an in-memory representation the engine uses at runtime. This is the first thing that runs on startup.

A workflow config defines:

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
  - from: mitigating
    to: monitoring
  - from: monitoring
    to: resolved
    timing_key: resolved_at
  - from: resolved
    to: closed
    rules:
      - type: rca_approved
      - type: stakeholder_assigned
      - type: plugin
        name: custom_rule         # calls a registered GovernanceRule plugin

timing_labels:
  detected_at:  "MTTD"
  ack_at:       "MTTA"
  mitigated_at: "MTTM"
  resolved_at:  "MTTR"
```

The loader validates:
- `initial_state` exists in `states`
- All `from`/`to` in transitions reference valid state names
- Exactly one state has `is_terminal: true`
- No transition creates an unreachable terminal state
- All `timing_key` values are valid identifiers

**What the loader exposes to the engine:**
```go
type WorkflowConfig struct {
    Name         string
    InitialState string
    States       map[string]State
    Transitions  []Transition
    TimingLabels map[string]string   // key → display label
}

func (c *WorkflowConfig) GetTransition(from, to string) (*Transition, bool)
func (c *WorkflowConfig) IsTerminal(state string) bool
func (c *WorkflowConfig) TimingLabelFor(key string) string
```

---

### `core/` — State machine engine

The engine is the most important package in the project. All state changes flow through it — nothing updates `current_state` directly.

**Transition execution flow:**

```
TransitionIncident(ctx, incidentID, targetState, userID)
  │
  ├── 1. Load incident from DB → get current_state
  ├── 2. Load WorkflowConfig for this incident
  ├── 3. GetTransition(current, target) → not found → reject: invalid transition
  ├── 4. Check user role is permitted for this transition → reject if not
  ├── 5. Run each rule in transition.Rules:
  │       field_required   → check incident field is non-empty
  │       stakeholder_assigned → check ≥1 stakeholder on incident
  │       rca_approved     → check RCA status == approved
  │       plugin           → call registered GovernanceRule by name
  │       → any failure → reject with rule name + reason
  │
  ├── 6. BEGIN DB TRANSACTION
  │       UPDATE incidents SET current_state = target, updated_at = now()
  │       INSERT INTO incident_audit_log (from, to, user, timestamp)
  │       If transition.timing_key set:
  │           INSERT INTO incident_timings (key, recorded_at, recorded_by)
  │           unless timing already locked
  │   COMMIT
  │
  └── 7. Emit event: incident.transitioned{id, from, to, user, timestamp}
```

The engine exposes:

```go
type Engine interface {
    CreateIncident(ctx context.Context, req CreateIncidentRequest) (*Incident, error)
    TransitionIncident(ctx context.Context, id uuid.UUID, targetState string, userID uuid.UUID) (*Incident, error)
    GetIncident(ctx context.Context, id uuid.UUID) (*Incident, error)
    ListIncidents(ctx context.Context, filters IncidentFilters) ([]*Incident, error)
    AddTimelineEntry(ctx context.Context, id uuid.UUID, entry TimelineEntry) error
    SetTiming(ctx context.Context, id uuid.UUID, key string, value time.Time, userID uuid.UUID) error
    LockTiming(ctx context.Context, id uuid.UUID, key string, userID uuid.UUID) error
    AddParticipant(ctx context.Context, id uuid.UUID, participant Participant) error
    GetAuditLog(ctx context.Context, id uuid.UUID) ([]*AuditEntry, error)
    GetMetrics(ctx context.Context, filters MetricFilters) (*Metrics, error)
}
```

---

### `plugins/` — Contracts (interfaces only, no implementations)

This package contains Go interfaces only. No implementations. This is the boundary between im-core and the outside world.

---

---

# Part 2: im-core Contracts

These are the extension points downstream consumers implement and register. Each interface is a named contract. im-core calls them; it never imports any implementation.

---

## Contract 1 — BridgePlugin

Manages communication bridges (video calls, chat rooms, etc.)

```go
package plugins

import (
    "context"
    "github.com/sprinklr/im-core/models"
)

type BridgePlugin interface {
    // Name returns the unique identifier for this bridge provider.
    // Used in API responses and config to identify which provider is active.
    Name() string

    // CreateBridge creates a new communication bridge for the given incident.
    // Returns the bridge record with URL and provider-specific metadata.
    CreateBridge(ctx context.Context, incident *models.Incident) (*models.Bridge, error)

    // AddParticipant adds a user to an existing bridge.
    AddParticipant(ctx context.Context, bridge *models.Bridge, user *models.User) error

    // GetBridgeURL returns the join URL for a bridge.
    // Called when rendering the bridge panel in the UI.
    GetBridgeURL(ctx context.Context, bridge *models.Bridge) (string, error)
}
```

**What im-core does with it:**
- Calls `CreateBridge` when the IM creates or attaches a bridge to an incident
- Calls `AddParticipant` when a participant is added through the UI
- Calls `GetBridgeURL` when the bridge panel is rendered

**What sprinklr-im registers:** `TeamsBridgePlugin` — creates Microsoft Teams meetings, manages Teams participants

**Default in im-core:** none. Bridge functionality is disabled unless a plugin is registered.

---

## Contract 2 — RCAProvider

Generates the initial RCA draft.

```go
type RCAProvider interface {
    // Name returns the unique identifier for this RCA provider.
    Name() string

    // GenerateDraft generates a first-draft RCA for the given incident.
    // Receives the full incident record, its complete timeline, and all participants.
    // Returns a populated RCA with sections pre-filled.
    // The IM can edit the draft after generation — this is a starting point only.
    GenerateDraft(
        ctx context.Context,
        incident  *models.Incident,
        timeline  []*models.TimelineEntry,
        participants []*models.Participant,
    ) (*models.RCA, error)
}
```

**What im-core does with it:**
- Calls `GenerateDraft` when the IM triggers RCA generation
- Stores the result as a draft RCA attached to the incident
- If no provider is registered, creates an empty RCA template instead

**What sprinklr-im registers:** `SprinklrAIRCAProvider` — calls Sprinklr's internal AI service with all incident context to generate a structured draft

**Default in im-core:** `TemplateRCAProvider` — creates an empty but correctly structured RCA with section headers. No intelligence, just structure.

---

## Contract 3 — NotifierPlugin

Sends notifications to external channels when lifecycle events occur.

```go
type NotifierPlugin interface {
    // Name returns the unique identifier for this notifier.
    Name() string

    // Notify is called after every event on the event bus.
    // The implementation decides which events it cares about.
    // Must be non-blocking — heavy work should be done in a goroutine.
    Notify(ctx context.Context, event Event, incident *models.Incident) error
}

// Event is emitted by the engine after every state change.
type Event struct {
    Type      EventType   // incident.created, incident.transitioned, rca.approved, etc.
    Timestamp time.Time
    ActorID   uuid.UUID
    Metadata  map[string]any
}

type EventType string
const (
    EventIncidentCreated     EventType = "incident.created"
    EventIncidentTransitioned EventType = "incident.transitioned"
    EventIncidentClosed      EventType = "incident.closed"
    EventRCAGenerated        EventType = "rca.generated"
    EventRCAApproved         EventType = "rca.approved"
    EventTimelineEntryAdded  EventType = "timeline.entry_added"
    EventParticipantAdded    EventType = "participant.added"
    EventActionItemCreated   EventType = "actionitem.created"
    EventSLABreached         EventType = "sla.breached"
)
```

**What im-core does with it:**
- After every engine action, emits an event to the event bus
- The event bus calls `Notify` on every registered notifier
- Multiple notifiers can be registered simultaneously

**What sprinklr-im registers:** `CRMNotifier` — notifies CSMs and account owners through Sprinklr's CRM when a customer-affecting incident is created or closed

**Default in im-core:** none. No notifications are sent unless a plugin is registered.

---

## Contract 4 — TicketingPlugin

Keeps an external ticketing system in sync with the incident.

```go
type TicketingPlugin interface {
    // Name returns the unique identifier for this ticketing integration.
    Name() string

    // OnCreated is called immediately after an incident is created.
    // Should create a corresponding ticket in the external system
    // and store the external reference on the incident.
    OnCreated(ctx context.Context, incident *models.Incident) error

    // OnTransitioned is called after every state transition.
    // Should update the external ticket's status to match.
    OnTransitioned(ctx context.Context, incident *models.Incident, from, to string) error

    // OnTimelineEntry is called when a timeline entry is added.
    // Should add a comment to the external ticket.
    OnTimelineEntry(ctx context.Context, incident *models.Incident, entry *models.TimelineEntry) error

    // OnActionItemCreated is called when an RCA action item is created.
    // Should create a subtask or linked ticket in the external system.
    OnActionItemCreated(ctx context.Context, incident *models.Incident, item *models.ActionItem) error
}
```

**What im-core does with it:**
- Calls `OnCreated` synchronously on incident creation
- Calls `OnTransitioned` synchronously on every state transition
- Calls `OnTimelineEntry` after every timeline entry is added
- Calls `OnActionItemCreated` when RCA action items are saved

**Default in im-core:** `JiraPlugin` — ships as the default ticketing integration. Creates Jira issues, syncs status using a configurable status mapping, adds comments on timeline entries, creates subtasks for action items.

**Status mapping is configurable in workflow config:**
```yaml
jira_status_mapping:
  investigating: "In Progress"
  mitigating:    "In Progress"
  monitoring:    "In Review"
  resolved:      "Done"
  closed:        "Done"
```

---

## Contract 5 — CustomerContextPlugin

Enriches an incident with customer-specific context at creation time.

```go
type CustomerContextPlugin interface {
    // Name returns the unique identifier for this plugin.
    Name() string

    // EnrichIncident is called during incident creation when a customerID is provided.
    // Returns customer metadata to be stored on the incident record.
    // The metadata is stored in incident.metadata["customer"] and returned via the API.
    EnrichIncident(ctx context.Context, customerID string, incident *models.Incident) (*CustomerContext, error)
}

type CustomerContext struct {
    CustomerID   string
    CustomerName string
    PlanType     string            // e.g. "Enterprise", "Pro"
    CSMName      string
    CSMID        string
    Extra        map[string]any    // any additional fields the plugin wants to store
}
```

**What im-core does with it:**
- During `CreateIncident`, if `customer_id` is provided in the request, calls `EnrichIncident`
- Stores the returned `CustomerContext` in `incident.metadata`
- Returns it via the GET /incidents/:id endpoint
- If no plugin is registered, `customer_id` is stored as a plain string with no enrichment

**Default in im-core:** none. Customer enrichment is disabled unless a plugin is registered.

**What sprinklr-im registers:** `SprinklrCRMPlugin` — fetches customer name, plan type, CSM assignment, and account health from Sprinklr's CRM. Also writes incident creation back to the CRM customer record.

---

## Contract 6 — GovernanceRule

A custom check that can be added to any transition in the workflow config.

```go
type GovernanceRule interface {
    // Name returns the identifier used in workflow config to reference this rule.
    // Example: "custom_rule" is referenced in config as: { type: plugin, name: custom_rule }
    Name() string

    // Check evaluates whether the transition should be allowed.
    // Returns:
    //   passed  bool   — true if the rule passes, false if it blocks the transition
    //   reason  string — human-readable explanation shown in the UI when blocking
    //   err     error  — system error (not a rule failure — use passed=false for that)
    Check(ctx context.Context, incident *models.Incident) (passed bool, reason string, err error)
}
```

**What im-core does with it:**
- Any transition in the workflow config can include `{ type: plugin, name: <rule_name> }`
- Before executing the transition, the engine calls `Check` on the registered rule
- If `passed` is false, the transition is blocked and `reason` is returned to the caller
- The UI displays all failing reasons in the closure checklist

**Default in im-core:** three built-in rule types that do not need registration:
- `rca_approved` — checks that an RCA exists with status `approved`
- `stakeholder_assigned` — checks that ≥1 stakeholder is assigned to the incident
- `field_required` — checks that a named field on the incident is non-empty

**What sprinklr-im can register:** any custom Sprinklr-specific checks, e.g. `crm_account_notified` — checks that the CRM has recorded a notification to the customer account.

---

## Contract 7 — Worker

A scheduled background job.

```go
type Worker interface {
    // Name returns the unique identifier for this worker.
    Name() string

    // Schedule returns a cron expression defining when this worker runs.
    // Example: "0 * * * *" = every hour on the hour
    Schedule() string

    // Run executes the worker's task.
    // The context will be cancelled if the scheduler is shutting down.
    // Workers must be idempotent — they may be called multiple times.
    Run(ctx context.Context) error
}
```

**im-core ships two default workers:**
- `SLACheckerWorker` — runs hourly. Finds incidents in non-terminal states that have exceeded expected durations by severity. Emits `EventSLABreached` for each.
- `RCAReminderWorker` — runs daily. Finds incidents that transitioned to a terminal state more than 48 hours ago with no approved RCA. Emits a notification event.

**What sprinklr-im registers:** `AISummaryWorker` — runs after every incident resolution, calls the AI service to generate a stakeholder summary. `CRMSyncWorker` — syncs closed incident data back to Sprinklr's CRM nightly.

---

## Plugin registry — how downstream registers everything

im-core exposes a `Server` type that accepts all plugin registrations before starting.

```go
// In im-core/api/server.go

type Server struct {
    engine          core.Engine
    pluginRegistry  *PluginRegistry
    scheduler       *workers.Scheduler
    router          *http.ServeMux
}

func NewServer(cfg Config) *Server

// Plugin registration — all optional
func (s *Server) RegisterBridgePlugin(p plugins.BridgePlugin)
func (s *Server) RegisterRCAProvider(p plugins.RCAProvider)
func (s *Server) RegisterNotifier(p plugins.NotifierPlugin)      // can call multiple times
func (s *Server) RegisterTicketingPlugin(p plugins.TicketingPlugin)
func (s *Server) RegisterCustomerContextPlugin(p plugins.CustomerContextPlugin)
func (s *Server) RegisterGovernanceRule(p plugins.GovernanceRule) // can call multiple times

// Extending the server
func (s *Server) AddRoutes(routes []Route)       // add Sprinklr-only API routes
func (s *Server) AddWorker(w plugins.Worker)      // add Sprinklr-only workers

func (s *Server) Run() error
```

**sprinklr-im's main.go looks exactly like this:**

```go
package main

import (
    core    "github.com/sprinklr/im-core/api"
    "github.com/sprinklr/sprinklr-im/plugins/teams"
    "github.com/sprinklr/sprinklr-im/plugins/ai"
    "github.com/sprinklr/sprinklr-im/plugins/crm"
    "github.com/sprinklr/sprinklr-im/api"
    "github.com/sprinklr/sprinklr-im/workers"
)

func main() {
    db  := connectDB()
    cfg := core.Config{
        DB:             db,
        Port:           8080,
        WorkflowConfig: "config/sprinklr_workflow.yaml",
    }

    server := core.NewServer(cfg)

    // Sprinklr plugins — all implement im-core interfaces
    server.RegisterBridgePlugin(teams.NewPlugin(teamsConfig))
    server.RegisterRCAProvider(ai.NewSprinklrProvider(aiConfig))
    server.RegisterNotifier(crm.NewNotifier(crmConfig))
    server.RegisterCustomerContextPlugin(crm.NewContextPlugin(crmConfig))
    server.RegisterGovernanceRule(crm.NewAccountNotifiedRule(crmConfig))

    // Sprinklr-only API routes on top of im-core
    server.AddRoutes(api.CustomerHistoryRoutes(db))
    server.AddRoutes(api.AdvancedAnalyticsRoutes(db))

    // Sprinklr-only workers
    server.AddWorker(workers.NewAISummaryWorker(aiConfig))
    server.AddWorker(workers.NewCRMSyncWorker(crmConfig))

    server.Run()
}
```

This is the entire integration surface between im-core and sprinklr-im. Everything Sprinklr-specific is in this file and the packages it imports. im-core never references any of them.

---

---

# Part 3: Database Schema

```sql
-- Which workflow config is driving this deployment
CREATE TABLE workflow_configs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL UNIQUE,
    config      JSONB NOT NULL,
    is_default  BOOLEAN DEFAULT false,
    created_at  TIMESTAMPTZ DEFAULT now()
);

-- Core incident record — no hardcoded lifecycle fields
CREATE TABLE incidents (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title              TEXT NOT NULL,
    severity           TEXT NOT NULL,         -- P0–P4, validated by config
    current_state      TEXT NOT NULL,         -- string, validated against workflow
    workflow_config_id UUID NOT NULL REFERENCES workflow_configs(id),
    description        TEXT,
    metadata           JSONB DEFAULT '{}',    -- customer context, external refs, etc.
    created_by         UUID NOT NULL,
    created_at         TIMESTAMPTZ DEFAULT now(),
    updated_at         TIMESTAMPTZ DEFAULT now()
);

-- Timing measurements — keys match workflow config timing_labels
-- Never hardcoded MTTD/MTTA columns
CREATE TABLE incident_timings (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id  UUID NOT NULL REFERENCES incidents(id),
    key          TEXT NOT NULL,               -- "detected_at", "mitigated_at", etc.
    recorded_at  TIMESTAMPTZ NOT NULL,
    recorded_by  UUID NOT NULL,
    locked       BOOLEAN DEFAULT false,
    note         TEXT,
    UNIQUE (incident_id, key)
);

-- Immutable audit trail — every transition recorded here
CREATE TABLE incident_audit_log (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id  UUID NOT NULL REFERENCES incidents(id),
    from_state   TEXT,                        -- null on creation
    to_state     TEXT NOT NULL,
    triggered_by UUID NOT NULL,
    triggered_at TIMESTAMPTZ DEFAULT now(),
    metadata     JSONB DEFAULT '{}'
);

-- Chronological log of updates posted during the incident
CREATE TABLE incident_timeline (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id  UUID NOT NULL REFERENCES incidents(id),
    content      TEXT NOT NULL,
    author_id    UUID NOT NULL,
    entry_type   TEXT NOT NULL,               -- "update", "system", "transition"
    created_at   TIMESTAMPTZ DEFAULT now()
);

-- The RCA document — sections are flexible JSONB
CREATE TABLE incident_rcas (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id  UUID NOT NULL UNIQUE REFERENCES incidents(id),
    status       TEXT NOT NULL DEFAULT 'draft', -- draft, in_review, approved
    sections     JSONB NOT NULL DEFAULT '{}',   -- keyed by section name
    approved_by  UUID,
    approved_at  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ DEFAULT now(),
    updated_at   TIMESTAMPTZ DEFAULT now()
);

-- People on the incident
CREATE TABLE incident_participants (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id  UUID NOT NULL REFERENCES incidents(id),
    user_id      UUID NOT NULL,
    role         TEXT NOT NULL,
    joined_at    TIMESTAMPTZ DEFAULT now(),
    UNIQUE (incident_id, user_id)
);

-- Stakeholders (leadership, CSMs — accountability, not responders)
CREATE TABLE incident_stakeholders (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id  UUID NOT NULL REFERENCES incidents(id),
    user_id      UUID NOT NULL,
    notified_at  TIMESTAMPTZ,
    UNIQUE (incident_id, user_id)
);

-- Follow-up action items from RCA
CREATE TABLE incident_action_items (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id  UUID NOT NULL REFERENCES incidents(id),
    description  TEXT NOT NULL,
    owner_id     UUID,
    due_date     DATE,
    priority     TEXT NOT NULL DEFAULT 'medium',
    status       TEXT NOT NULL DEFAULT 'open',
    external_ref TEXT,                        -- Jira key, linear ID, etc.
    created_at   TIMESTAMPTZ DEFAULT now()
);

-- Active bridges attached to an incident
CREATE TABLE incident_bridges (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    incident_id  UUID NOT NULL REFERENCES incidents(id),
    provider     TEXT NOT NULL,               -- "teams", "zoom", etc.
    external_id  TEXT NOT NULL,               -- provider-specific room ID
    url          TEXT,
    metadata     JSONB DEFAULT '{}',
    created_at   TIMESTAMPTZ DEFAULT now()
);
```

**Key design decisions:**
- `current_state` is a plain `TEXT` column. The engine validates it against the workflow config at runtime. No database enum.
- `incident_timings` uses a `key` string, not fixed columns. Any timing label from the workflow config can be stored here.
- `metadata` JSONB on incidents is where plugin-stored data lives — customer context, CRM references, external IDs.
- `incident_rcas.sections` is JSONB. Section names come from convention, not a fixed schema.

---

---

# Part 4: Build Phases

## Phase 0 — Week 1: Architecture alignment

Do not write production code this week. Align on decisions that are expensive to change later.

**What to finalize:**
- Workflow config schema — agree on the YAML structure, validate it covers Sprinklr's lifecycle and a generic SRE lifecycle
- API contract — list every endpoint, agree on request/response shapes. Frontend and backend must agree before either writes code.
- Plugin interface signatures — finalize all 7 interfaces. Once downstream code depends on these, changing them is a breaking change.
- Database schema — review and agree. Migrations from the start.
- Repository setup — im-core and sprinklr-im repos created, Go modules initialized, CI configured.

**Output:** a written decisions doc in the repo covering all of the above. No code without it.

---

## Phase 1 — Weeks 2–4: im-core engine

Build the core that everything else depends on. No API, no UI — just the engine working correctly.

**Order within this phase:**

1. **Database migrations** — write all tables. No logic, just schema.

2. **Models** — Go structs for Incident, Timeline, RCA, Participant, Bridge, ActionItem, AuditEntry. These are shared everywhere.

3. **Workflow config loader** — parse and validate YAML config. Write extensive tests for invalid configs. This is the most logic-dense non-obvious piece of the project.

4. **State machine engine** — implement `TransitionIncident`. Start with the happy path, then add each rejection case. Test every valid and invalid transition. Test rule evaluation. Test that timing is captured correctly.

5. **Event bus** — simple sync pub/sub. Engine emits events. Registry calls subscribers. Keep it simple — no queuing, no async at this stage.

6. **Audit log** — write on every transition inside the same DB transaction as the state update.

7. **Remaining engine methods** — CreateIncident, AddTimelineEntry, SetTiming, LockTiming, AddParticipant, GetMetrics.

**Done when:** full test suite passes covering every transition including illegal ones, rule failures, and timing capture. No API needed yet.

---

## Phase 2 — Weeks 3–6: im-core REST API

Build the HTTP layer on top of the engine. Can start in week 3 once the engine's method signatures are stable.

**Endpoints to implement:**

```
POST   /v1/incidents
GET    /v1/incidents
GET    /v1/incidents/:id
POST   /v1/incidents/:id/transition
GET    /v1/incidents/:id/timeline
POST   /v1/incidents/:id/timeline
GET    /v1/incidents/:id/rca
PUT    /v1/incidents/:id/rca
POST   /v1/incidents/:id/rca/approve
GET    /v1/incidents/:id/timings
PUT    /v1/incidents/:id/timings/:key
POST   /v1/incidents/:id/timings/:key/lock
POST   /v1/incidents/:id/participants
POST   /v1/incidents/:id/stakeholders
GET    /v1/incidents/:id/audit
GET    /v1/metrics
GET    /v1/workflow-config           ← returns active config for frontend use
```

**Rules for handlers:**
- No business logic in handlers. Validate input, call engine, return result.
- Failed transitions return HTTP 422 with a structured error body listing which rules failed.
- Invalid state names return HTTP 400.
- All errors include a machine-readable `code` field alongside the human `message`.

---

## Phase 3 — Weeks 4–7: Plugin system + default Jira integration

Build the plugin registry and the first real plugin.

**Plugin registry:**
- Implement `PluginRegistry` that holds one of each plugin type (except Notifier and GovernanceRule which support multiple)
- Wire registry into engine so governance rule checks call registered rules
- Wire registry into API handlers so bridge and RCA endpoints call registered plugins
- Wire event bus to call all registered notifiers on every event

**Default Jira plugin:**
- Implement `TicketingPlugin` for Jira
- Configure via environment variables: `JIRA_URL`, `JIRA_TOKEN`, `JIRA_PROJECT_KEY`
- Status mapping read from workflow config `jira_status_mapping` section
- Handle Jira API failures gracefully — Jira being down must not block incident state transitions

**Default CRON workers:**
- Implement scheduler that runs registered workers on their cron schedule
- Implement `SLACheckerWorker` and `RCAReminderWorker`
- Workers must be idempotent

---

## Phase 4 — Weeks 3–7: Frontend (parallel with phases 2–3)

Single UI package `@im/ui` in `im-core-ui/`. All components — base and Sprinklr-specific — live here during the dev phase. Whether the UI gets split out alongside im-core when it is open-sourced is a decision for later.

Starts in week 3 once the API contract is agreed. Builds in parallel with backend API work.

**Week 3: Setup**
- Initialize `@im/ui` npm package
- Set up Storybook
- Define TypeScript types matching agreed API response shapes
- Build primitive components: Badge, Timestamp, StatusPill, Avatar, SeverityBadge

**Weeks 4–7: Components — build in this order**

Each component is built, documented in Storybook, and reviewed before the next one starts.

1. `CSOForm` — incident creation. Accepts `extraFields` prop.
2. `Timeline` — event list with entry input. Accepts `entryActions` prop.
3. `TimingPanel` — timing values with lock/unlock. Labels come from workflow config API response — not hardcoded.
4. `BridgePanel` — bridge URL and participants. Accepts `bridgeProviders` and `onCreateBridge` props.
5. `StakeholderPanel` — add/remove stakeholders.
6. `RCAPage` — full RCA view. Accepts `headerActions` prop.
7. `ClosureModal` — governance checklist. Checks passed as props — not hardcoded.
8. `IncidentLog` — searchable table.
9. `MetricsDashboard` — timing metric charts.
10. `CustomerDetailPage` — Sprinklr-specific. Active + past incidents for a customer with live status and RCA links.
11. `AdvancedAnalyticsPage` — Sprinklr-specific. Leadership dashboards with trend and recurrence data.

**Extension props rule — non-negotiable:**
Every base component accepts `headerActions`, `onX` callbacks, and `extraFields` props. This keeps Sprinklr-specific additions non-invasive and makes a future UI split straightforward if needed.

---

## Phase 5 — Weeks 7–9: sprinklr-im layer

Build the Sprinklr-specific layer on top of im-core. This is where Sprinklr's integrations live.

**Backend plugins — implement in this order:**
1. `CRMContextPlugin` — enriches incidents with customer, CSM, and plan data from Sprinklr CRM
2. `TeamsBridgePlugin` — creates Teams meetings, manages participants
3. `CRMNotifier` — notifies CSMs on incident creation and resolution
4. `SprinklrAIRCAProvider` — generates AI RCA drafts using Sprinklr's AI service
5. `AISummaryWorker` — post-resolution stakeholder summary generation
6. `CRMSyncWorker` — nightly sync of closed incident data to CRM

**Sprinklr-only API routes:**
```
GET  /v1/customers/:id/incidents         ← customer CSO history
GET  /v1/customers/:id/incidents/active  ← active incidents for a customer
GET  /v1/analytics/trends                ← leadership trend analysis
GET  /v1/analytics/recurring             ← recurring issue patterns
```

**Sprinklr UI work (all in `im-core-ui/` for now):**
- Wire `CSOForm` with CRM customer picker via `extraFields`
- Wire `RCAPage` with AI generate button via `headerActions`
- Build `CustomerDetailPage` — active + past incidents for a customer with live status and RCA links
- Build `AdvancedAnalyticsPage` — leadership dashboards with trend and recurrence data

---

## Phase 6 — Weeks 9–10: Integration, hardening, and demo

**Integration:**
- End-to-end test: create incident → progress through all states → generate RCA → approve → close → verify Jira synced, Teams bridge created, CRM notified, timing captured at every step
- Confirm all plugin calls happen at the right lifecycle moments
- Confirm governance rules correctly block the resolved → closed transition

**Hardening:**
- Load test the state machine with concurrent transitions on the same incident
- Confirm the Jira plugin failing does not break incident transitions
- Confirm invalid workflow configs are rejected at startup with clear errors
- Confirm that adding a new state to the workflow config requires zero code changes

**Demo criteria:**
A complete incident lifecycle must be demonstrable from the UI:
- IM creates a CSO, Teams bridge auto-created, Jira ticket auto-created
- IM progresses through states, timing captured automatically
- RCA generated via AI, edited, approved
- Closure blocked until RCA approved and stakeholder assigned
- Incident closed, RCA link shared with stakeholders
- Incident visible in leadership dashboard with correct metrics

---

## Rules that apply to every phase

**No hardcoded state names in engine code.** If the string "investigating" or "resolved" appears in im-core outside of test fixtures and config examples, it is a bug.

**No business logic in API handlers.** Handlers validate input and call the engine. If a handler contains an if-statement not related to input validation, it belongs in the engine or a plugin.

**All state changes go through the engine.** Nothing updates `current_state` directly in the database. The engine is the only writer of that field.

**Plugin interfaces are breaking changes when modified.** Treat them like a public API. Think before adding a parameter. Once sprinklr-im depends on them, removing or changing a method signature breaks the build.

**sprinklr-im never imports im-core internals.** It imports `github.com/sprinklr/im-core/api`, `github.com/sprinklr/im-core/plugins`, and `github.com/sprinklr/im-core/models` only. Never internal packages.

**The Jira plugin failing must not fail the transition.** Integrations are best-effort. Core incident management continues even if external systems are down.

---

## Future: extracting im-core into its own repository

im-core will eventually be open-sourced as a standalone Go module in its own public repository. This section describes when to do it and exactly how.

**When to split:**
- im-core's plugin interfaces have been stable for at least one full sprint with no signature changes
- The full demo criteria in Phase 6 have been met
- No known architectural decisions are pending that would require changing a public interface

Do not split early. The cost of managing two repos during active design iteration is high. The monorepo exists precisely to avoid that cost.

**How to split:**

1. Create a new public repository `github.com/sprinklr/im-core`
2. Copy the `im-core/` directory into it as the repo root — preserve full git history using `git filter-repo`
3. Publish an initial release: `v0.1.0`
4. In `sprinklr-im/go.mod`, replace the local reference with the published version:
   ```
   require github.com/sprinklr/im-core v0.1.0
   ```
5. Delete `go.work` from the monorepo
6. Verify `sprinklr-im` builds cleanly against the published module with no local overrides
7. Update CI to build sprinklr-im against the published im-core version only

**After the split:**
- Changes to im-core require a version bump and a `go get` update in sprinklr-im
- Any change to a plugin interface is a minor version bump at minimum
- sprinklr-im's `go.mod` pins the exact im-core version in use — no floating references
