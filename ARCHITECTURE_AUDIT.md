# Complete Architecture Audit: Incident Management Platform

**Date:** 2026-06-15
**Auditor:** Principal Engineer / Solutions Architect
**Scope:** Full-stack incident management platform (im-core + sprinklr-im + sprinklr-im-ui)

---

# Table of Contents

1. [Phase 1 — Repository Discovery](#phase-1--repository-discovery)
2. [Phase 2 — Runtime Architecture](#phase-2--runtime-architecture)
3. [Phase 3 — Integration Architecture](#phase-3--integration-architecture)
4. [Phase 4 — Data Architecture](#phase-4--data-architecture)
5. [Phase 5 — Event Architecture](#phase-5--event-architecture)
6. [Phase 6 — Infrastructure Architecture](#phase-6--infrastructure-architecture)
7. [Phase 7 — Security Architecture](#phase-7--security-architecture)
8. [Phase 8 — Diagram Extraction](#phase-8--diagram-extraction)
9. [Phase 9 — Presentation Mode Output](#phase-9--presentation-mode-output)

---

# Phase 1 — Repository Discovery

## 1.1 Repository Overview

The codebase is a **Go workspace monorepo** with three major components:

| Component | Path | Language | Role |
|-----------|------|----------|------|
| `im-core` | `im-core/` | Go 1.26 | Open-core engine — state machine, workflow, plugin registry, REST API |
| `sprinklr-im` | `sprinklr-im/` | Go 1.26 | Product layer — Sprinklr-specific plugins, customer routes, AI summary |
| `sprinklr-im-ui` | `sprinklr-im-ui/` | React 18 + TypeScript | Single-page application frontend |

---

## 1.2 Frontend Architecture

### Frameworks & Libraries
- **React 18.3.1** with functional components
- **TypeScript 5.6.3** for type safety
- **Vite 5.4.8** as build tool and dev server
- **React Router DOM 7.15.1** for client-side routing
- **MSAL Browser + React 3.30.0 / 2.2.0** for Azure AD authentication
- **Lucide React** for iconography

### Routing Structure
Routes are defined declaratively in `src/app/routeConfig.tsx`:

| Route | Page | Permission Required | Nav Visible |
|-------|------|---------------------|-------------|
| `/` | Dashboard | — | Yes |
| `/incidents` | Incidents List | `incident.list` | Yes |
| `/incident/new` | Create Incident | `incident.create` | No |
| `/incident/:incidentID` | Incident Detail | `incident.list` | No |
| `/incident/:incidentID/rca` | RCA Page | `incident.read` | No |
| `/customers` | Customer List | — | Yes |
| `/customer/:customerId` | Customer Detail | — | No |
| `/insights` | Advanced Analytics | — | No |
| `/unauthorized` | Unauthorized | — | No |

**Key Design:** Pre-render permission guards via `<PermissionRouteGuard>` layout routes. The guard resolves BEFORE the page component mounts, preventing unauthorized UI flicker.

### State Management
- **No global state library** (no Redux, Zustand, or Jotai observed)
- API data is fetched per-component using direct `fetch` wrappers
- RBAC state is cached centrally in `AuthSession` provider (fetched from `GET /api/me`)
- Authentication tokens managed via `tokenManager.ts` with MSAL integration

### API Communication Layer
- Central HTTP client: `src/api/client.ts`
- Bearer token injected from MSAL on every request
- Custom header `X-User-Display-Name` forwarded for audit purposes
- Error handling: JSON error bodies parsed; 401 triggers `im:api401` custom event
- Base URL: `VITE_IM_CORE_BASE_URL`

### Authentication Flow
1. User loads SPA → MSAL redirects to Azure AD v2.0 authorize endpoint
2. Azure AD returns ID token + access token for `api://{CLIENT_ID}/access` scope
3. MSAL caches tokens in `localStorage`
4. Every API call retrieves token via `getAccessToken()` and sends as `Authorization: Bearer {token}`
5. Backend validates token, extracts Entra claims (OID, email, name, groups)

### RBAC Implementation (Frontend)
- Frontend permissions are **UX-level only** — never security boundaries
- Backend is the single source of truth for authorization
- Permission strings: dot-namespaced (`incident.create`, `bridge.manage`, `incident.read`)
- Permissions fetched from `GET /api/me` and cached in `AuthSession`
- Route guards hide UI; backend middleware rejects unauthorized API calls

### Major Pages / Modules
| Module | Location | Key Features |
|--------|----------|------------|
| Dashboard | `pages/Dashboard/` | Overview metrics, active incidents |
| Incidents List | `pages/Incidents/` | Filterable, paginated incident list |
| Incident Detail | `pages/IncidentDetail/` | Full incident view: notes, timeline, action items, bridge, RCA |
| Create Incident | `pages/IncidentForm/` | Multi-step form with workflow-aware fields |
| RCA | `pages/RCApage/` | RCA editing, approval workflow |
| Customers | `pages/Customers/` | Customer history, active incidents per customer |
| Advanced Analytics | `pages/AdvancedAnalytics/` | Leadership trend analysis |

---

## 1.3 Backend Architecture

### Service Boundaries
The backend is split into two Go modules with strict import rules:

```
┌─────────────────────────────────────────────────────────┐
│                    sprinklr-im (product layer)          │
│  Teams bridge · AI summary · Directory · CRM notifier     │
│  PagerDuty · Custom governance rules · Customer routes    │
│                                                         │
│  registers plugins ───────────────────────────────┐       │
└───────────────────────────────────────────────────┼───────┘
                                                    │
┌───────────────────────────────────────────────────▼───────┐
│                     im-core (engine layer)                │
│  State machine · Workflow config · Governance engine      │
│  REST API · Plugin registry · Default Jira integration    │
│  Timeline · Notes · Action Items · Attachments · RCA      │
│  Integration worker · Summary hooks · Audit log           │
└───────────────────────────────────────────────────────────┘
```

**Critical Rule:** `sprinklr-im` may only import `im-core/api`, `im-core/plugins`, `im-core/models`. Importing `im-core/internal/...` is a bug.

### Package / Module Structure

#### im-core
```
im-core/
  api/              → Server bootstrap, public API (NewServer, Register*, Run)
  config/           → Workflow YAML loader + validator, form options loader
  core/             → Internal state machine engine
  models/           → Shared Go structs (Incident, Bridge, TimelineEntry, etc.)
  plugins/          → Public plugin interface contracts (7 extension points)
  integrations/jira/→ Default Jira TicketingPlugin implementation
  workers/          → IntegrationWorker (DB outbox polling), CRON scheduler
  db/               → Database migrations
  internal/
    config/         → App env config (DB URL, port)
    database/       → Connection, migration runner, GORM registry
    engine/         → Plugin registry, engine initialization
    handler/        → HTTP handlers (Gin-based)
    logger/         → Structured JSON logger
    middleware/     → CORS, Auth, RBAC (RequirePermission)
    service/        → Thin service layer (attachment, bridge participant, dashboard, stakeholder, user search)
    authz/          → Group-based permission resolver
    audit/          → Audit log writer
```

#### sprinklr-im
```
sprinklr-im/
  cmd/server/        → Production binary entry point
  api/               → Sprinklr-only HTTP routes (customer history, analytics)
  plugins/
    teams/           → BridgePlugin + UsersPlugin (Microsoft Teams)
    directory/       → DirectoryPlugin (Entra ID user/group search)
    ai/              → RCAProvider (AI-generated RCA drafts)
    crm/             → NotifierPlugin + CustomerContextPlugin + GovernanceRule
    summary/         → SummaryPlugin (AI summary generation)
    pagerduty/       → NotifierPlugin + ServiceDiscoveryPlugin
    governance/      → Custom governance rules
  internal/
    auth/            → Entra OIDC token parsing, claims extraction
    authz/           → Group permissions loader from env
    customer/        → Customer store and routes
    summary/         → Summary service, event service, workers, LLM integration
  db/                → Sprinklr-only migrations
  workers/           → AISummaryWorker, CRMSyncWorker
```

### Handler Layer
All handlers live in `im-core/internal/handler/` and use **Gin**:

| Handler | File | Responsibility |
|---------|------|----------------|
| IncidentHandler | `incident.go` | CRUD, transitions, bridge, timeline, state timings |
| IncidentTimelineHandler | `incident_timeline.go` | Timeline entries CRUD |
| IncidentNoteHandler | `incident_note.go` | Notes CRUD + Jira sync job enqueue |
| IncidentActionItemHandler | `incident_action_item.go` | Action items CRUD |
| BridgeParticipantHandler | `bridge_participant.go` | Bridge creation, participant/group management |
| RCAHandler | `rca.go` | RCA get/update/approve |
| AttachmentHandler | `attachment.go` | File upload/download (MinIO/S3) |
| StakeholderHandler | `stakeholder.go` | Stakeholder add/remove/list |
| DashboardHandler | `dashboard.go` | Metrics aggregation |
| DirectoryHandler | `directory.go` | User/group search (delegates to DirectoryPlugin) |
| UserSearchHandler | `user_search.go` | People picker (delegates to UsersPlugin) |

**Handler Rule:** Handlers validate input, call the engine/service, and return JSON. No business logic in handlers.

### Service Layer
Thin service layer in `im-core/internal/service/`:

| Service | Responsibility |
|---------|----------------|
| AttachmentService | Upload to MinIO/S3, presigned URLs, DB record management |
| BridgeParticipantService | Add individual participants, expand groups via DirectoryPlugin, Graph API calls |
| DashboardService | SQL aggregation for metrics |
| StakeholderService | Stakeholder CRUD |
| UserSearchService | Delegates to UsersPlugin |

### Repository / Data Access Layer
- **GORM v2** is the ORM
- No explicit repository abstraction — handlers/services use GORM directly
- Models in `im-core/models/` define GORM tags, relationships, and table names
- Migrations managed via `gorm.AutoMigrate` and separate SQL migration files

### Plugin Architecture
im-core exposes **7 extension points** via Go interfaces in `im-core/plugins/`:

1. **TicketingPlugin** — Sync with external ticket system (Jira default)
2. **BridgePlugin** — Create/manage meeting bridges (Teams implementation)
3. **NotifierPlugin** — Send notifications on lifecycle events (PagerDuty, CRM)
4. **RCAProvider** — Generate RCA draft (AI provider)
5. **CustomerContextPlugin** — Enrich incident with customer metadata
6. **GovernanceRule** — Custom transition validation rules
7. **Worker** — Scheduled background jobs (CRON)
8. **UsersPlugin** — User search / people picker
9. **DirectoryPlugin** — Entra ID user/group discovery
10. **SummaryPlugin** — AI summary generation
11. **ServiceDiscoveryPlugin** — Service catalog lookup (PagerDuty)

### Worker Architecture
Two worker types:
1. **IntegrationWorker** (`im-core/workers/integration_worker.go`) — Polls DB for pending `IntegrationJob` records, executes async plugin calls
2. **CRON Workers** (`im-core/workers/manager.go`) — Scheduled jobs (SLA checker, RCA reminder, AI summary refresh)

### Integration Architecture
All external integrations go through the plugin system:
- **Jira:** Default TicketingPlugin in `im-core/integrations/jira/`
- **Teams:** BridgePlugin + UsersPlugin in `sprinklr-im/plugins/teams/`
- **Directory:** DirectoryPlugin in `sprinklr-im/plugins/directory/`
- **PagerDuty:** NotifierPlugin + ServiceDiscoveryPlugin in `sprinklr-im/plugins/pagerduty/`
- **AI Summary:** SummaryPlugin in `sprinklr-im/plugins/summary/`

### Verification: Layered Architecture

```
Frontend (React SPA)
    ↓  HTTPS + Bearer Token
API Layer (Gin Router, /api/*)
    ↓  AuthMiddleware → RequirePermission
Handlers (Input validation, DTO binding)
    ↓  Call service or plugin registry
Services (Thin orchestration, DB transactions)
    ↓  GORM
Repositories (GORM Models + DB)
    ↓  PostgreSQL
```

**Reality Check:** ✅ Matches the intended architecture. Handlers do not contain business logic. State changes go through the engine. Plugin boundaries are clean.

---

# Phase 2 — Runtime Architecture

## 2.1 Incident Creation — End-to-End Flow

```
User (React SPA)
  → POST /api/incident
    → AuthMiddleware (Bearer token → Entra claims)
    → RequirePermission("incident.create")
    → IncidentHandler.Create()
      → Generate DisplayID (INC-000001)
      → BEGIN DB TRANSACTION
        → INSERT incidents (title, severity, service, team, initial_state)
        → INSERT important_urls (dedicated table)
        → INSERT integration_jobs (type: "ticket.create", provider: "jira", status: pending)
        → INSERT integration_jobs (type: "bridge.create", provider: "teams", status: pending) [if bridge requested]
        → INSERT integration_jobs (type: "notification.trigger", provider: "pagerduty", status: pending)
        → INSERT state_timing (state: investigating, entered_at: now)
        → INSERT timeline_entry (type: "create", message: "Incident created")
        → INSERT attachments (if any)
      → COMMIT
    → Trigger onIncidentCreated hook → EventService.AddIncidentCreatedEvent → ContextEvent table
    → Trigger summaryTrigger(incidentID) → Kafka topic (optional) / SummaryWorker
    → Audit log: "INCIDENT_CREATED"
    → Return 201 with incident + job IDs

Background (IntegrationWorker, 5s poll)
  → Claim pending integration_jobs
  → handleTicketCreate
    → JiraPlugin.OnCreated()
      → Build ADF payload from template
      → POST /rest/api/3/issue
      → INSERT tickets (external_id, external_url)
  → handleBridgeCreate
    → TeamsPlugin.CreateBridge()
      → Acquire Graph token (client_credentials)
      → POST /users/{organizer}/onlineMeetings
      → INSERT bridges (external_id, url, metadata)
  → handleNotificationTrigger
    → PagerDutyPlugin.Notify()
      → Send on-call notification
```

## 2.2 Incident Update — End-to-End Flow

```
User
  → PATCH /api/incidents/:id
    → RequirePermission("incident.update")
    → IncidentHandler.Update()
      → Parse incident ID
      → Validate allowlisted fields: title, description, severity, service, team, metadata, attachments, important_urls
      → BEGIN DB TRANSACTION
        → Load existing metadata → merge patch
        → DELETE + INSERT attachments (replace strategy)
        → DELETE + INSERT important_urls (replace strategy)
        → UPDATE incidents (allowlisted fields only)
      → COMMIT
      → INSERT timeline_entry (type: "update")
      → IF core fields changed → INSERT integration_jobs (type: "ticket.update", provider: "jira")
      → Audit log: "INCIDENT_UPDATED"
      → Trigger onIncidentUpdated hook → EventService.AddIncidentUpdatedEvent
      → Trigger summaryTrigger(incidentID)
      → Return 200 with updated incident

Background (IntegrationWorker)
  → handleTicketUpdate
    → JiraPlugin.OnUpdated()
      → PUT /rest/api/3/issue/{key} (summary, description, priority, labels)
```

## 2.3 Workflow Transition — End-to-End Flow

```
User
  → POST /api/incidents/:id/transition
    → RequirePermission("incident.transition")
    → IncidentHandler.Transition()
      → Load incident + preload RCA, Tickets, StateTimings
      → Validate transition exists in workflow config
      → Validate rules:
        → rca_approved: Check RCA table status == "approved"
        → stakeholder_assigned: Check CustomerID != nil
        → plugin rules: Call registered GovernanceRule.Check()
      → BEGIN DB TRANSACTION
        → UPDATE previous StateTiming (set exited_at, duration_seconds)
        → INSERT new StateTiming (state: target, entered_at: now)
        → UPDATE incidents.current_state = target
        → INSERT timeline_entry (type: "state_change", message: "Moved from X to Y")
        → INSERT integration_jobs (type: "ticket.transition", provider: "jira", metadata: {from, to})
        → IF terminal state → INSERT integration_jobs (type: "notification.resolve", provider: "pagerduty")
        → Audit log: "INCIDENT_TRANSITIONED"
      → COMMIT
      → Trigger onStateChange hook → EventService.AddStateChangeEvent
      → Trigger summaryTrigger(incidentID)
      → Return 200

Background (IntegrationWorker)
  → handleTicketTransition
    → JiraPlugin.OnTransitioned()
      → GET /rest/api/3/issue/{key}/transitions
      → Find transition ID matching target status from workflow mapping
      → POST /rest/api/3/issue/{key}/transitions
      → SOFT FAIL if transition not found (no hard error)
      → UPDATE incident.state_timings JSONB
```

## 2.4 Bridge Creation — End-to-End Flow

```
User
  → POST /api/incidents/:id/bridges
    → RequirePermission("bridge.manage")
    → BridgeParticipantHandler.CreateBridge()
      → Validate incident exists
      → TeamsPlugin.CreateBridge()
        → Acquire Graph token (client_credentials)
        → POST /users/{organizer}/onlineMeetings
        → Build Bridge model (provider: "teams", external_id: meetingID, url: joinUrl)
      → INSERT bridges (with metadata: meeting_subject, chat_id, online_meeting_id)
      → IF groupIds provided → DirectoryPlugin.GetGroupMembers() → TeamsPlugin.AddParticipant() for each
      → IF participants provided → TeamsPlugin.AddParticipant() for each
      → Audit log: "BRIDGE_CREATED"
      → Return 201
```

## 2.5 Participant Management — End-to-End Flow

### Individual User Addition
```
User
  → POST /api/incidents/:id/bridges/:bridgeId/participants
    → RequirePermission("bridge.manage")
    → BridgeParticipantHandler.AddParticipants()
      → BridgeParticipantService.AddParticipants()
        → Load bridge from DB
        → TeamsPlugin.AddParticipant()
          → Get existing attendees from Graph (GET /users/{organizer}/onlineMeetings/{id})
          → Check duplicate by UPN
          → PATCH /users/{organizer}/onlineMeetings/{id} (full attendee list replacement)
          → Update bridge metadata with new participant list
        → Update bridge metadata in DB
      → Audit log: "BRIDGE_PARTICIPANTS_ADDED"
      → Return 200
```

### Group Addition
```
User
  → POST /api/incidents/:id/bridges/:bridgeId/groups
    → RequirePermission("bridge.manage")
    → BridgeParticipantHandler.AddGroups()
      → BridgeParticipantService.AddGroups()
        → DirectoryPlugin.GetGroupMembers(groupID) [paginated via Graph]
        → For each member: TeamsPlugin.AddParticipant()
      → Audit log: "BRIDGE_GROUPS_ADDED"
      → Return 200
```

### Directory Lookup (People Picker)
```
User types in people picker
  → GET /api/directory/users/search?q={query}
    → RequirePermission("incident.read")
    → DirectoryHandler.SearchUsers()
      → DirectoryPlugin.SearchUsers()
        → Acquire Graph token
        → GET /users?$filter=startswith(displayName,'{query}')
      → Return user list (id, displayName, email, upn)
```

### Current Participant Retrieval
```
User opens bridge detail
  → GET /api/incidents/:id/bridges/:bridgeId/participants
    → RequirePermission("bridge.manage")
    → BridgeParticipantHandler.GetBridgeParticipants()
      → TeamsPlugin.GetMeetingParticipants()
        → GET /users/{organizer}/onlineMeetings/{id} → extract attendees
      → Return participant list
```

## 2.6 Stakeholder Management

```
Storage: incident_stakeholders table
  → ID, IncidentID, UserID, DisplayName, Email, AddedBy, AddedAt

Add Stakeholder
  → POST /api/incidents/:id/stakeholders
    → RequirePermission("incident.update")
    → StakeholderHandler.AddStakeholders()
      → INSERT incident_stakeholders

Remove Stakeholder
  → DELETE /api/incidents/:id/stakeholders/:userId
    → RequirePermission("incident.update")
    → DELETE incident_stakeholders

Retrieve Stakeholders
  → GET /api/incidents/:id/stakeholders
    → RequirePermission("incident.read")
    → SELECT * FROM incident_stakeholders WHERE incident_id = ?

Permissions: Stakeholders are NOT used for RBAC. They are informational only.
```

## 2.7 Notes Flow

```
User writes note
  → POST /api/incidents/:id/notes
    → RequirePermission("incident.update")
    → IncidentNoteHandler.CreateNote()
      → BEGIN TRANSACTION
        → INSERT notes (text, author, author_id, author_email, author_display_name)
        → IF TicketingPlugin registered → INSERT integration_jobs (type: "note.create", provider: "jira", metadata: {note_id})
      → COMMIT
      → Trigger onNoteCreated hook → EventService.AddNoteEvent → ContextEvent table
      → Trigger summaryTrigger(incidentID)
      → Return 201

Background (IntegrationWorker)
  → handleNoteCreate
    → JiraPlugin.OnNoteCreated()
      → Find parent ticket
      → Build ADF comment from note text + author
      → POST /rest/api/3/issue/{key}/comment
```

## 2.8 Action Item Flow

```
Create
  → POST /api/incidents/:id/action-items
    → RequirePermission("incident.update")
    → INSERT action_items (title, description, assignee, status: "open")
    → INSERT integration_jobs (type: "actionitem.create", provider: "jira", metadata: {action_item_id})
    → Timeline entry: "Action item created"

Background
  → JiraPlugin.OnActionItemCreated()
    → POST /rest/api/3/issue (sub-task, parent = incident ticket)
    → UPDATE action_items (external_ticket_id, external_ticket_url)

Update
  → PUT /api/incidents/:id/action-items/:actionItemId
    → UPDATE action_items
    → INSERT integration_jobs (type: "actionitem.update", provider: "jira")

Background
  → JiraPlugin.OnActionItemUpdated()
    → PUT /rest/api/3/issue/{subtask_key} (summary, description, assignee, duedate)

Delete
  → DELETE /api/incidents/:id/action-items/:actionItemId
    → DELETE action_items (no Jira sync for delete)
```

## 2.9 RCA Flow

```
Storage: rcas table
  → ID, IncidentID, Content (JSONB), Status (draft/approved), ApprovedBy, ApprovedAt

Editing
  → PATCH /api/incidents/:id/rca
    → RequirePermission("incident.update")
    → RCAHandler.UpdateRCA()
      → UPDATE rcas (content)

Approval
  → POST /api/incidents/:id/rca/approve
    → RequirePermission("incident.update")
    → RCAHandler.ApproveRCA()
      → UPDATE rcas (status: "approved", approved_by, approved_at)
      → INSERT integration_jobs (type: "rca.approved", provider: "jira")

Workflow Dependency
  → Transition to "closed" requires:
    → rca_approved rule: Check rcas.status == "approved"
    → stakeholder_assigned rule: Check incident.customer_id != nil
    → custom plugin rule: Call governance plugin

Close-state Dependency
  → RCA must be approved before terminal transition
  → Enforcement is in Transition handler validateRules()

Background (RCA Approval)
  → JiraPlugin.OnRCAApproved()
    → POST /rest/api/3/issue/{key}/comment with formatted RCA summary
```

## 2.10 Summary Flow

```
Architecture:
  → Summary generation is triggered by events, NOT on-demand
  → Trigger sources: note creation, timeline entry, incident created/updated, state change

Kafka Involvement (Optional)
  → Topic: incident-context-events
  → Producer: EventService (after DB commit)
  → Consumer: TriggerProcessor (pass-through to summary worker)
  → Note: In current implementation, the summary worker is triggered directly via function callback

Summary Generation (Background)
  → SummaryWorker.Trigger(incidentID)
    → SummaryService.Generate()
      → 1. Get SummaryPlugin (AI)
      → 2. Load latest summary for incremental generation
      → 3. Fetch all ContextEvents for incident
      → 4. Filter only new events (after last summary timestamp)
      → 5. Call SummaryPlugin.Generate(input: {events, previous_summary})
      → 6. Version = latest.version + 1
      → 7. INSERT incident_summaries (version, status, summary_json, generated_at)
      → 8. UPDATE incident_summary_cursors (last_event_id, last_occurred_at, last_summary_version)

Storage
  → incident_summaries: ID, IncidentID, Version, Status, SummaryJSON, GeneratedAt
  → incident_summary_cursors: IncidentID, LastEventID, LastOccurredAt, LastSummaryVersion

Retrieval
  → GET /api/incidents/:id/summary
    → Return latest summary for incident

UI Display
  → Incident detail page shows "AI Summary" panel
  → Includes: what_happened, current_state, current_impact, actions_taken, next_steps, confidence, missing_sources

Refresh Worker
  → SummaryRefreshWorker runs every minute
  → Polls non-resolved/closed incidents
  → If ContextEvents exist, triggers summary generation
```

---

# Phase 3 — Integration Architecture

## 3.1 Jira Integration

### Authentication
- **Mechanism:** Basic Auth with email + API token
- **Environment Variables:** `JIRA_BASE_URL`, `JIRA_EMAIL`, `JIRA_API_TOKEN`, `JIRA_PROJECT_KEY`, `JIRA_ISSUE_TYPE`, `JIRA_SUBTASK_ISSUE_TYPE`
- **Client:** Custom HTTP client in `im-core/integrations/jira/client.go`

### Plugin Architecture
- Implements `plugins.TicketingPlugin` interface
- Lives in `im-core/integrations/jira/` (default plugin, shipped with engine)
- Registered via `server.RegisterDefaultPlugins()`

### Template Rendering
- Uses embedded YAML template (`org_default.yaml`)
- Builds ADF (Atlassian Document Format) payloads for descriptions and comments
- Severity mapped to Jira priority names

### Ticket Creation
- Trigger: `IntegrationJob` type `ticket.create`
- Handler: `JiraPlugin.OnCreated()`
- Flow: Build ADF payload → POST `/rest/api/3/issue` → Store ticket record in DB

### Ticket Updates
- Trigger: `IntegrationJob` type `ticket.update`
- Handler: `JiraPlugin.OnUpdated()`
- Flow: PUT `/rest/api/3/issue/{key}` (summary, description, priority, labels)

### Transitions
- Trigger: `IntegrationJob` type `ticket.transition`
- Handler: `JiraPlugin.OnTransitioned()`
- Flow: GET transitions → Match target status from workflow config → POST transition
- **Soft-fail:** If transition ID not found, logs warning and returns nil (does not fail job)

### Comments
- Note creation synced as Jira comment
- Trigger: `IntegrationJob` type `note.create`
- Handler: `JiraPlugin.OnNoteCreated()`
- Flow: Build ADF comment with author + note text → POST `/rest/api/3/issue/{key}/comment`

### Action Item Sync
- Action items synced as Jira sub-tasks
- Trigger: `IntegrationJob` type `actionitem.create` / `actionitem.update`
- Handler: `JiraPlugin.OnActionItemCreated()` / `OnActionItemUpdated()`
- Flow: POST sub-task with parent link → Update action_items with external_ticket_id

### RCA Approval Sync
- RCA approval posted as Jira comment
- Trigger: `IntegrationJob` type `rca.approved`
- Handler: `JiraPlugin.OnRCAApproved()`
- Flow: Build ADF comment with RCA summary, approved by, timestamp

### Error Handling & Retry
- All Jira operations executed by `IntegrationWorker`
- Retry strategy: Exponential backoff + jitter (2^attempts minutes + 0-30s jitter)
- Max 5 attempts, then job marked as FAILED
- Panic recovery in worker
- Stale job recovery: Jobs stuck in RUNNING for >15 min are reset to PENDING

### Jira Sequence Diagram

```
User → API: PATCH /incidents/:id (update title)
API → DB: UPDATE incidents
API → DB: INSERT integration_jobs (ticket.update, pending)
API → User: 200 OK

IntegrationWorker (poll 5s)
  → DB: SELECT ... FOR UPDATE SKIP LOCKED (pending jobs)
  → DB: UPDATE status = running
  → JiraPlugin.OnUpdated()
    → Jira API: GET /issue/{key}
    → Jira API: PUT /issue/{key} (fields)
  → DB: UPDATE status = completed
```

---

## 3.2 Microsoft Teams Integration

### Authentication
- **Mechanism:** OAuth2 client_credentials (App-only flow)
- **Token Endpoint:** `https://login.microsoftonline.com/{tenant}/oauth2/v2.0/token`
- **Scope:** `https://graph.microsoft.com/.default`
- **Environment Variables:** `TEAMS_CLIENT_ID`, `TEAMS_CLIENT_SECRET`, `TEAMS_TENANT_ID`, `TEAMS_ORGANIZER_ID`

### Meeting Creation
- Trigger: Incident creation with `bridge.mode: "create"` OR direct `POST /bridges`
- Handler: `TeamsPlugin.CreateBridge()` → `GraphClient.CreateMeeting()`
- Graph Endpoint: `POST /users/{organizerId}/onlineMeetings`
- Returns: `joinWebUrl`, `onlineMeetingId`, `chatInfo.threadId`
- Stored in: `bridges` table with metadata JSONB

### Participant Management
- Individual: `GraphClient.AddParticipantToMeeting()`
  - GET current attendees → Check duplicate by UPN → PATCH full attendee list
  - Uses per-meeting mutex to prevent concurrent replacement race conditions
- Group expansion: `DirectoryPlugin.GetGroupMembers()` → Iterate and add each

### Graph API Endpoints Used
| Endpoint | Purpose |
|----------|---------|
| `POST /oauth2/v2.0/token` | Acquire access token |
| `POST /users/{id}/onlineMeetings` | Create meeting |
| `GET /users/{id}/onlineMeetings/{meetingId}` | Get meeting + attendees |
| `PATCH /users/{id}/onlineMeetings/{meetingId}` | Update attendees |
| `GET /users?$filter=startswith(displayName,...)` | Search users |
| `GET /users/{id}/onlineMeetings/{meetingId}/chatMessages` | Fetch chat |
| `GET /users/{id}/onlineMeetings/{meetingId}/transcripts` | Fetch transcripts |
| `GET /users/{id}/onlineMeetings/{meetingId}/transcripts/{id}/content` | Fetch transcript content |

### Failure Handling
- Graph API errors logged with structured slog
- Meeting creation failure: IntegrationJob fails after 5 retries
- Participant addition failure: Logged, but bridge record remains valid
- Missing Teams license or invalid user: Graph returns 400/404, logged as error

### Teams Sequence Diagram

```
User → API: POST /incidents/:id/bridges
API → TeamsPlugin: CreateBridge(ctx, incident)
TeamsPlugin → Graph: POST /users/{organizer}/onlineMeetings
Graph → TeamsPlugin: {joinUrl, meetingId, chatId}
TeamsPlugin → API: Bridge model
API → DB: INSERT bridges
API → User: 201 {bridge}

User → API: POST /incidents/:id/bridges/:id/participants
API → TeamsPlugin: AddParticipant(meetingId, email)
TeamsPlugin → Graph: GET /users/{organizer}/onlineMeetings/{id}
TeamsPlugin → Graph: PATCH /users/{organizer}/onlineMeetings/{id} (attendees + new)
API → DB: UPDATE bridges.metadata
API → User: 200
```

---

## 3.3 Directory / Entra ID Integration

### Authentication
- Same as Teams: OAuth2 client_credentials against Entra ID tenant
- Reuses token caching with 5-minute expiration buffer
- Environment variables: `TENANT_ID`, `API_CLIENT_ID`, `CLIENT_SECRET`

### Search Flow
- User types in people picker or group picker
- Frontend: `GET /api/directory/users/search?q=...`
- Backend: DirectoryHandler → DirectoryPlugin → GraphClient
- Graph: `GET /users?$filter=startswith(displayName,'...')&$select=id,displayName,mail,userPrincipalName&$top=50`

### Group Search
- `GET /api/directory/groups/search?q=...`
- Graph: `GET /groups?$filter=startswith(displayName,'...')&$select=id,displayName,mail&$top=50`

### Group Members Lookup
- `GET /api/directory/groups/:id/members`
- Graph: `GET /groups/{id}/members?$select=id,displayName,mail,userPrincipalName`
- Pagination: Follows `@odata.nextLink` until exhausted
- Filters: Only includes objects with `@odata.type: "#microsoft.graph.user"`

### Directory Sequence Diagram

```
User (typing in people picker)
  → Frontend: GET /api/directory/users/search?q=john
  → API: DirectoryHandler.SearchUsers
  → DirectoryPlugin.SearchUsers
  → GraphClient: Acquire token
  → Graph API: GET /users?$filter=startswith(displayName,'john')
  → Graph API: Returns user array
  → DirectoryPlugin: Map to DirectoryUser[]
  → API: Return JSON
  → Frontend: Render dropdown

User (adding group to bridge)
  → Frontend: POST /api/bridges/:id/groups {groupIds: [...]}
  → API: BridgeParticipantHandler.AddGroups
  → BridgeParticipantService.AddGroups
  → DirectoryPlugin.GetGroupMembers(groupId)
  → Graph API: GET /groups/{id}/members (paginated)
  → For each member: TeamsPlugin.AddParticipant()
  → API: Return result
```

---

# Phase 4 — Data Architecture

## 4.1 Entity Catalog

### Incident
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | Unique identifier |
| DisplayID | String (unique) | Human-readable ID (INC-000001) |
| Title | String | Incident title |
| Description | String | Detailed description |
| Severity | String | P1/P2/P3/etc. |
| CurrentState | String | Workflow state (investigating, mitigating, etc.) |
| WorkflowName | String | Associated workflow config |
| Service | String | Affected service |
| Team | String | Assigned team |
| CustomerID | *String | Linked customer (nullable) |
| Metadata | JSONB | Flexible key-value store (extended_details, attachments, etc.) |
| StateTimings | JSONB | Map of state → entered timestamp |
| OnCallNotifiedAt | *Time | PagerDuty notification timestamp |
| CreatedBy | UUID | Creator user ID |
| CreatedAt / UpdatedAt | Time | Audit timestamps |

**Relationships:** Has many Tickets, Bridges, IntegrationJobs, ActionItems, Attachments, ImportantURLs, StateTimings, Notes, Stakeholders. Has one RCA.

### Ticket
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| PluginName | String | Integration provider ("jira") |
| ExternalID | String | Jira issue key (e.g., SRE-123) |
| ExternalURL | String | Jira browse URL |

**Relationships:** Belongs to Incident.

### Bridge
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| Provider | String | "teams" |
| ExternalID | String | Teams meeting ID |
| URL | String | Teams join URL |
| Metadata | JSONB | meeting_subject, chat_id, online_meeting_id, participants |

**Relationships:** Belongs to Incident. Table name: `incident_bridges`.

### TimelineEntry
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| Type | String | create, update, state_change, note, attachment |
| Author | String | Who created |
| Title | String | Short title |
| Message | String | Full message |
| Editable | Bool | Can user edit? |
| Metadata | JSONB | Additional context (e.g., from/to states) |

**Relationships:** Belongs to Incident. Cascading delete.

### ActionItem
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| Title | String | |
| Description | String | |
| Assignee | String | |
| Status | String | open, in_progress, done, cancelled |
| DueDate | *Time | |
| ExternalTicketID | *String | Jira sub-task key |
| ExternalTicketURL | *String | Jira sub-task URL |
| CreatedBy / UpdatedBy | UUID | |

**Relationships:** Belongs to Incident.

### Note
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| Text | String | Note content |
| Author | String | Raw author identifier |
| AuthorID | String | Entra OID |
| AuthorEmail | String | Email |
| AuthorDisplayName | String | Display name |

**Relationships:** Belongs to Incident. Table name: `incident_notes`.

### Attachment
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| FileName | String | |
| ObjectKey | String (unique) | MinIO/S3 object key |
| ContentType | String | MIME type |
| FileSize | Int64 | |
| UploadedBy | UUID | |

**Relationships:** Belongs to Incident.

### Stakeholder (IncidentStakeholder)
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| UserID | String | Entra ID |
| DisplayName | String | |
| Email | String | |
| AddedBy | String | |
| AddedAt | Time | |

**Relationships:** Belongs to Incident. Unique index on (incident_id, user_id).

### ImportantURL
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| Title | String | |
| URL | String | |

**Relationships:** Belongs to Incident.

### StateTiming
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| State | String | |
| EnteredAt | Time | |
| ExitedAt | *Time | |
| DurationSeconds | *Float64 | |

**Relationships:** Belongs to Incident.

### RCA
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK (unique) | One RCA per incident |
| Content | JSONB | summary, description, etc. |
| Status | String | draft / approved |
| ApprovedBy | String | |
| ApprovedAt | *Time | |

**Relationships:** Belongs to Incident. Table name: `rcas`.

### Summary
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| Version | Int | Incremental version |
| Status | String | success / failed |
| SummaryJSON | JSONB | Generated summary fields |
| GeneratedAt | Time | |

**Relationships:** Belongs to Incident. Table name: `incident_summaries`.

### SummaryCursor
| Field | Type | Purpose |
|-------|------|---------|
| IncidentID | UUID PK | |
| LastEventID | UUID | Last processed context event |
| LastOccurredAt | Time | |
| LastSummaryVersion | Int | |

**Relationships:** Belongs to Incident. Table name: `incident_summary_cursors`.

### ContextEvent
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| Source | String | note, timeline, incident, jira, teams |
| SourceID | String | Original entity ID |
| EventType | String | note_added, state_change, created, chat, comment, transcript |
| OccurredAt | Time | |
| Author | String | |
| ContentHash | String | |
| Text | String | Event text |
| Metadata | JSONB | |
| IngestedAt | Time | |

**Relationships:** Belongs to Incident. Table name: `incident_context_events`.

### IntegrationJob
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| IncidentID | UUID FK | |
| Type | String | ticket.create, ticket.update, bridge.create, note.create, actionitem.create, actionitem.update, ticket.transition, notification.trigger, notification.resolve, rca.approved |
| Provider | String | jira, teams, pagerduty |
| Status | String | pending, running, completed, failed |
| Attempts | Int | Retry count |
| LastError | String | |
| NextRetry | *Time | |
| Metadata | JSONB | Context (e.g., note_id, action_item_id) |

**Relationships:** Belongs to Incident.

### AuditLog
| Field | Type | Purpose |
|-------|------|---------|
| ID | UUID PK | |
| ActorOID | String | |
| ActorEmail | String | |
| Action | String | INCIDENT_CREATED, INCIDENT_UPDATED, etc. |
| Resource | String | incident, bridge, etc. |
| ResourceID | String | |
| CreatedAt | Time | |

---

## 4.2 Entity Relationship Diagram (Mermaid)

```mermaid
erDiagram
    INCIDENT ||--o{ TICKET : has
    INCIDENT ||--o{ BRIDGE : has
    INCIDENT ||--o{ TIMELINE_ENTRY : records
    INCIDENT ||--o{ ACTION_ITEM : tracks
    INCIDENT ||--o{ NOTE : contains
    INCIDENT ||--o{ ATTACHMENT : has
    INCIDENT ||--o{ IMPORTANT_URL : has
    INCIDENT ||--o{ STAKEHOLDER : has
    INCIDENT ||--o{ STATE_TIMING : tracks
    INCIDENT ||--o| RCA : requires
    INCIDENT ||--o{ INTEGRATION_JOB : spawns
    INCIDENT ||--o{ SUMMARY : generates
    INCIDENT ||--o{ CONTEXT_EVENT : produces
    SUMMARY ||--|| SUMMARY_CURSOR : tracked_by

    INCIDENT {
        uuid id PK
        string display_id UK
        string title
        string severity
        string current_state
        string workflow_name
        string service
        string team
        string customer_id
        jsonb metadata
        jsonb state_timings
        timestamp oncall_notified_at
        uuid created_by
        timestamp created_at
        timestamp updated_at
    }

    TICKET {
        uuid id PK
        uuid incident_id FK
        string plugin_name
        string external_id
        string external_url
    }

    BRIDGE {
        uuid id PK
        uuid incident_id FK
        string provider
        string external_id
        string url
        jsonb metadata
    }

    TIMELINE_ENTRY {
        uuid id PK
        uuid incident_id FK
        string type
        string author
        string title
        string message
        boolean editable
        jsonb metadata
    }

    ACTION_ITEM {
        uuid id PK
        uuid incident_id FK
        string title
        string description
        string assignee
        string status
        timestamp due_date
        string external_ticket_id
        string external_ticket_url
    }

    NOTE {
        uuid id PK
        uuid incident_id FK
        string text
        string author
        string author_id
        string author_email
        string author_display_name
    }

    ATTACHMENT {
        uuid id PK
        uuid incident_id FK
        string file_name
        string object_key UK
        string content_type
        int64 file_size
        uuid uploaded_by
    }

    STAKEHOLDER {
        uuid id PK
        uuid incident_id FK
        string user_id
        string display_name
        string email
        string added_by
        timestamp added_at
    }

    IMPORTANT_URL {
        uuid id PK
        uuid incident_id FK
        string title
        string url
    }

    STATE_TIMING {
        uuid id PK
        uuid incident_id FK
        string state
        timestamp entered_at
        timestamp exited_at
        float duration_seconds
    }

    RCA {
        uuid id PK
        uuid incident_id FK
        jsonb content
        string status
        string approved_by
        timestamp approved_at
    }

    INTEGRATION_JOB {
        uuid id PK
        uuid incident_id FK
        string type
        string provider
        string status
        int attempts
        string last_error
        timestamp next_retry_at
        jsonb metadata
    }

    SUMMARY {
        uuid id PK
        uuid incident_id FK
        int version
        string status
        jsonb summary_json
        timestamp generated_at
    }

    SUMMARY_CURSOR {
        uuid incident_id PK
        uuid last_event_id
        timestamp last_occurred_at
        int last_summary_version
    }

    CONTEXT_EVENT {
        uuid id PK
        uuid incident_id FK
        string source
        string source_id
        string event_type
        timestamp occurred_at
        string author
        string content_hash
        string text
        jsonb metadata
        timestamp ingested_at
    }

    AUDIT_LOG {
        uuid id PK
        string actor_oid
        string actor_email
        string action
        string resource
        string resource_id
        timestamp created_at
    }
```

---

# Phase 5 — Event Architecture

## 5.1 Kafka Usage

### Current Kafka Configuration
- **Broker:** Confluent Kafka 7.2.1
- **Zookeeper:** Confluent Zookeeper 7.2.1
- **Topic:** `incident-context-events` (1 partition, replication factor 1)
- **Connection:** `PLAINTEXT://localhost:9092` (external), `PLAINTEXT_INTERNAL://kafka:29092` (internal Docker)

### Producers
- **EventService** (sprinklr-im): Writes `ContextEvent` records to DB directly
- **Summary Trigger:** Function callback mechanism is primary; Kafka is optional pass-through

### Consumers
- **TriggerProcessor** (`sprinklr-im/internal/summary/processor/trigger_processor.go`): Reads from `incident-context-events` topic and passes messages through to a writer
- **Note:** Current implementation is a simple pass-through; no actual summary generation triggered from Kafka consumer directly

### Message Schemas
- No explicit Avro/Protobuf schema registry observed
- Messages appear to be plain JSON or simple byte strings
- ContextEvent structure is the de facto schema

### Critical Observation
**Kafka is minimally used in the current architecture.** The primary event flow is:
1. Handler commits to DB
2. Handler calls `onNoteCreated` / `onIncidentCreated` / `onStateChange` hooks
3. Hooks call `EventService.Add*Event()` → writes to `context_events` table
4. Hooks call `summaryTrigger()` → directly triggers `SummaryWorker`

The Kafka topic `incident-context-events` exists and is wired, but the actual summary generation is driven by **database-backed events** (ContextEvent table) + **direct function callbacks**, not by Kafka consumption.

## 5.2 Database Outbox Usage

### Job Creation
Every async operation that needs to call an external integration is written as an `IntegrationJob` record in the same transaction as the primary business operation:

| Operation | Job Type | Provider |
|-----------|----------|----------|
| Incident created | `ticket.create` | jira |
| Incident created | `bridge.create` | teams |
| Incident created | `notification.trigger` | pagerduty |
| Incident updated | `ticket.update` | jira |
| State transition | `ticket.transition` | jira |
| Terminal state | `notification.resolve` | pagerduty |
| Note created | `note.create` | jira |
| Action item created | `actionitem.create` | jira |
| Action item updated | `actionitem.update` | jira |
| RCA approved | `rca.approved` | jira |

### Polling
- **IntegrationWorker** polls every 5 seconds
- Uses `SELECT ... FOR UPDATE SKIP LOCKED` to atomically claim jobs
- Updates status from `pending` to `running`
- Recovers stale jobs (running > 15 minutes) back to `pending`

### Worker Execution
- Worker holds reference to `PluginRegistry`
- Dispatches job to appropriate plugin based on `job.Type` and `job.Provider`
- Each handler loads the relevant entity from DB, then calls plugin method

### Retry Handling
- Max attempts: 5
- Backoff: `2^attempts` minutes + jitter (0-30s)
- After max attempts: Status = `failed`, no more retries
- Panic recovery: Catches panics, logs, marks job as failed

## 5.3 Critical Evaluation: Kafka vs. DB Outbox

### Why DB Outbox is Used for Integration Jobs
1. **Exactly-once semantics:** Job creation is in the same transaction as the business operation
2. **Observability:** Jobs are queryable in the database; UI can show status
3. **Recovery:** Worker crash recovery is trivial (reset stale jobs)
4. **Simplicity:** No need for additional infrastructure complexity

### Why Kafka is Used (Sparingly) for Summary Events
1. **Decoupling:** Summary generation is a secondary concern, not critical path
2. **Potential fan-out:** Multiple consumers could read context events (analytics, AI, notifications)
3. **Historical intent:** The architecture envisions event-driven summary generation

### Architectural Inconsistencies
| Issue | Risk | Recommendation |
|-------|------|----------------|
| Kafka topic exists but consumer is pass-through only | Dead code / confusion | Either fully implement Kafka-driven summary or remove Kafka topic |
| Summary generation triggered via direct callback, not Kafka | Kafka is not the actual source of truth | Clarify event architecture: Kafka is optional/aspirational |
| ContextEvent table acts as both event log and summary input | Dual responsibility | Consider separating event log from summary input queue |

### Risks
1. **Kafka is not the actual event backbone** — Removing Kafka would not break the system today
2. **ContextEvent table grows unbounded** — No retention policy or partitioning strategy observed
3. **Summary generation is tightly coupled** — TriggerProcessor does not actually trigger summary generation; it just forwards messages

### Recommended Future State
```
Current:  DB Outbox → IntegrationWorker → Plugins (Jira, Teams)
          DB ContextEvent + Callback → SummaryWorker

Target:   DB Outbox → IntegrationWorker → Plugins (unchanged)
          Kafka → ContextEventTopic → SummaryConsumer → SummaryWorker
          OR
          DB ContextEvent → Change Data Capture → Kafka → SummaryConsumer
```

**Recommendation:** Implement CDC (Debezium) on `context_events` table to produce to Kafka, then have SummaryConsumer read from Kafka. This gives true event-driven architecture without dual-writing.

---

# Phase 6 — Infrastructure Architecture

## 6.1 Runtime Dependencies

| Dependency | Version | Role | Required |
|------------|---------|------|----------|
| Frontend (React SPA) | 18.3.1 | User interface | Yes |
| Backend (Go) | 1.26 | API server | Yes |
| PostgreSQL | 15 | Primary database | Yes |
| Kafka | 7.2.1 (Confluent) | Event streaming | Optional |
| Zookeeper | 7.2.1 | Kafka coordination | Only if Kafka used |
| MinIO | Latest | S3-compatible object storage | Yes (for attachments) |
| Microsoft Graph API | v1.0 | Teams + Directory | Yes (for Teams features) |
| Jira REST API | v3 | Ticketing | Yes (for Jira features) |
| Azure AD / Entra ID | v2.0 | Authentication | Yes |
| Ollama | Latest | Local LLM for summary | Optional (local dev only) |

## 6.2 Local Development Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Developer Machine                    │
│                                                         │
│  ┌─────────────┐    ┌─────────────┐    ┌───────────┐  │
│  │  React SPA  │    │  Go Backend │    │  Ollama   │  │
│  │   (Vite)    │    │  (:8000)    │    │ (:11434)  │  │
│  └──────┬──────┘    └──────┬──────┘    └───────────┘  │
│         │                  │                            │
│         └──────────────────┘                            │
│                     │                                   │
│         ┌───────────┴───────────┐                       │
│         │                       │                       │
│  ┌──────▼──────┐      ┌─────────▼─────────┐            │
│  │ PostgreSQL  │      │      MinIO        │            │
│  │  (:5432)    │      │ (:9000 / :9001)  │            │
│  └─────────────┘      └─────────────────┘            │
│                                                         │
│  ┌─────────────────────────────────────────────┐       │
│  │  Kafka (:9092) + Zookeeper (:2181)          │       │
│  │  (Optional — not critical for local dev)     │       │
│  └─────────────────────────────────────────────┘       │
└─────────────────────────────────────────────────────────┘
         │
         ▼
┌─────────────────────────────────────────────────────────┐
│              External Services (Internet)               │
│  Microsoft Graph API (Teams, Directory)                 │
│  Jira Cloud (Atlassian)                                 │
│  Azure AD (Authentication)                              │
└─────────────────────────────────────────────────────────┘
```

## 6.3 Docker Architecture

From `docker-compose.yml`:

```
Services:
  ┌─────────────────┐
  │   postgres      │  ← Primary DB, port 5432
  │  (postgres:15)  │     Volume: postgres_data
  └─────────────────┘
  ┌─────────────────┐
  │      minio      │  ← Object storage, ports 9000/9001
  │(minio/minio)    │     Volume: minio_data
  │  minio-init     │  ← Bucket creation on startup
  └─────────────────┘
  ┌─────────────────┐
  │   zookeeper     │  ← Kafka coordination, port 2181
  │(cp-zookeeper)  │
  └─────────────────┘
  ┌─────────────────┐
  │     kafka       │  ← Event broker, port 9092
  │  (cp-kafka)     │     Listeners: PLAINTEXT (external), PLAINTEXT_INTERNAL (Docker)
  │   kafka-init    │  ← Topic creation on startup
  └─────────────────┘
  ┌─────────────────┐
  │     ollama      │  ← Local LLM, port 11434
  │  (ollama/ollama)│     Volume: ollama_data
  │  Model: qwen2.5:1.5b │
  └─────────────────┘

External (not in docker-compose):
  ┌─────────────────┐
  │   sprinklr-im   │  ← Go backend (built locally or separate image)
  │   cmd/server    │     Port: 8000 (default)
  └─────────────────┘
  ┌─────────────────┐
  │  sprinklr-im-ui │  ← React SPA (built locally or served via nginx)
  │    (vite)       │     Port: 5173 (dev) or 80 (prod)
  └─────────────────┘
```

## 6.4 Production Kubernetes Architecture

**Inferred from codebase and Docker Compose:**

```
┌─────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                     │
│                                                         │
│  ┌─────────────────────────────────────────────────────┐  │
│  │                   Ingress / ALB                      │  │
│  │         im.sprinklr.com / api.im.sprinklr.com       │  │
│  └─────────────────────────────────────────────────────┘  │
│                      │                    │               │
│         ┌────────────┘                    └────────────┐  │
│         ▼                                              ▼  │
│  ┌─────────────┐                              ┌────────────┐│
│  │  Frontend   │                              │  Backend   ││
│  │   (nginx)   │                              │   (Go)     ││
│  │   3 replicas│                              │   3 replicas││
│  │  Port: 80   │                              │  Port: 8000 ││
│  └─────────────┘                              └────────────┘│
│                                                      │    │
│  ┌─────────────────────────────────────────────────────┐   │
│  │              Service Mesh / Internal Network         │   │
│  └─────────────────────────────────────────────────────┘   │
│         │           │            │            │            │
│  ┌──────▼─────┐ ┌───▼────┐ ┌────▼─────┐ ┌────▼─────┐     │
│  │ PostgreSQL │ │  MinIO │ │   Kafka  │ │ Zookeeper│     │
│  │  StatefulSet│ │ (S3)   │ │  Cluster │ │ (Kafka)  │     │
│  │  Primary+Replica │ │        │ │  3 brokers│ │  3 nodes │     │
│  └─────────────┘ └────────┘ └──────────┘ └──────────┘     │
│                                                         │
│  ┌─────────────────────────────────────────────────────┐  │
│  │              ConfigMap / Secrets                       │  │
│  │  • workflow-config (sprinklr_workflow.yaml)          │  │
│  │  • form-options-config (form_options.yaml)           │  │
│  │  • jira-credentials (API token)                    │  │
│  │  • teams-credentials (client secret)                 │  │
│  │  • azure-ad-config (tenant, client IDs)              │  │
│  │  • group-permissions-json (RBAC)                    │  │
│  │  • db-connection-string (secret)                     │  │
│  │  • minio-credentials (secret)                        │  │
│  └─────────────────────────────────────────────────────┘  │
│                                                         │
│  ┌─────────────────────────────────────────────────────┐  │
│  │              Persistent Volumes                      │  │
│  │  • postgres-data (ReadWriteOnce)                     │  │
│  │  • minio-data (ReadWriteOnce)                        │  │
│  │  • kafka-data (ReadWriteOnce per broker)             │  │
│  └─────────────────────────────────────────────────────┘  │
│                                                         │
│  ┌─────────────────────────────────────────────────────┐  │
│  │              Background Workers (CronJobs/Deployments)│  │
│  │  • IntegrationWorker (Deployment, 1 replica)          │  │
│  │  • SummaryRefreshWorker (Deployment, 1 replica)       │  │
│  │  • JiraPollWorker (Deployment, optional)              │  │
│  │  • TeamsPollWorker (Deployment, optional)              │  │
│  │  • CRMSyncWorker (CronJob, nightly)                 │  │
│  │  • SLAChecker (CronJob, periodic)                    │  │
│  │  • RCAReminder (CronJob, periodic)                   │  │
│  └─────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
```

---

# Phase 7 — Security Architecture

## 7.1 Authentication Flow

```
Browser (User)
  → Load sprinklr-im-ui
  → MSAL redirects to:
    https://login.microsoftonline.com/{tenant}/oauth2/v2.0/authorize
      ?client_id={frontend_client_id}
      &scope=openid profile email api://{backend_client_id}/access
      &redirect_uri={frontend_url}
      &prompt=select_account

Azure AD
  → Authenticates user
  → Consents to scopes
  → Redirects back to frontend with authorization code

Browser
  → MSAL exchanges code for tokens
  → Stores access_token, id_token in localStorage
  → Calls backend API with:
    Authorization: Bearer {access_token}
    X-User-Display-Name: {name}

Backend (im-core)
  → AuthMiddleware
    → Validates Bearer prefix
    → Extracts token
    → Calls ClaimsParser (appAuth.ParseEntraClaims)
      → Validates JWT signature (OIDC discovery)
      → Extracts OID, Email, Name, Groups from token claims
    → Sets gin context: user_oid, user_email, user_name, user_groups
    → c.Next() (proceed to handler)
```

## 7.2 RBAC Flow

```
Handler (e.g., incident.Create)
  → middleware.RequirePermission("incident.create")
    → Reads user_groups from gin context
    → Calls authz.HasPermission(groups, "incident.create")
      → Looks up groupPermissions map (loaded from env JSON)
      → For each group user belongs to:
        → Check if group has "*" or "incident.create"
      → Returns true/false
    → If false: Abort 403
    → If true: c.Next()

Handler executes
  → Audit log captures actor OID + email for every mutation
```

## 7.3 Permission Enforcement Points

| Layer | Enforcement | Mechanism |
|-------|-------------|-----------|
| Frontend | UX-level | PermissionRouteGuard hides routes |
| API Router | HTTP-level | `middleware.RequirePermission()` on every route |
| Backend | Authorization | `authz.HasPermission()` checks group→permission mapping |
| Database | Not applicable | No row-level security observed |

### Permission Registry
Backend permissions (from env `GROUP_PERMISSIONS_JSON`):
- `incident.create`, `incident.read`, `incident.update`, `incident.list`
- `incident.transition`, `incident.close`
- `bridge.manage`, `bridge.groups.manage`

Frontend permission constants (from `src/rbac/permissions/`):
- `INCIDENT_CREATE`, `INCIDENT_READ`, `INCIDENT_LIST`, `INCIDENT_UPDATE`
- `BRIDGE_MANAGE`, `BRIDGE_GROUPS_MANAGE`

## 7.4 Plugin Security Boundaries

- **Plugin interfaces are public APIs** — Changes require version bumps
- **sprinklr-im cannot import im-core internals** — Enforced by code review
- **Plugin registry is mutable at runtime** — Plugins registered during server init only
- **Plugin failures do not roll back transactions** — Documented design choice

## 7.5 File Upload Security

- Upload: `POST /api/incidents/:id/attachments` → `multipart/form-data`
- Storage: MinIO/S3 (configurable via `STORAGE_ENDPOINT`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY`)
- Object keys: UUID-based, unique index
- Download: `GET /api/attachments/:id/download`
  - Path-based attachments: Validates against `ATTACHMENTS_DIR` with `filepath.Rel` to prevent path traversal
  - URL-based attachments: Redirects to presigned URL

## 7.6 External Integration Security

| Integration | Secret Storage | Rotation | Notes |
|-------------|---------------|----------|-------|
| Jira | Env vars (`JIRA_API_TOKEN`) | Manual | API token stored in plain env |
| Teams | Env vars (`TEAMS_CLIENT_SECRET`) | Manual | Client secret for Graph API |
| Directory | Same as Teams | Manual | Reuses same Entra app or separate |
| Azure AD | Same as Teams | Automatic | JWT validation via OIDC discovery |
| MinIO | Env vars (`STORAGE_ACCESS_KEY`) | Manual | Dev credentials in `.env.example` |

**Risk:** All secrets loaded from environment variables. No secret management system (Vault, AWS Secrets Manager) observed.

## 7.7 Secret Management

- `.env` file at repo root (loaded by `godotenv`)
- `.env.local` for local overrides (not committed)
- `.env.example` documents required variables (no actual secrets)
- `.gitignore` excludes `.env` and `.env.local`
- `.gitleaks.toml` configured for secret scanning

**Production Recommendation:** Move to Kubernetes Secrets or external secret operator (e.g., External Secrets Operator with AWS Secrets Manager / Azure Key Vault).

---

# Phase 8 — Diagram Extraction

## 8.1 Required Diagrams for Presentation

### System-Level Diagrams

| # | Diagram Name | Purpose | Audience | Complexity | Components |
|---|-------------|---------|----------|------------|------------|
| 1 | **High-Level System Architecture** | Show the three-tier system and external boundaries | Leadership, Architects | Low | React SPA, Go Backend, PostgreSQL, MinIO, Kafka, Azure AD, Jira, Teams, Graph API |
| 2 | **Monorepo Module Boundaries** | Explain im-core vs sprinklr-im separation | Engineering Managers, Senior Engineers | Low | im-core engine, sprinklr-im product, plugin contracts, import rules |
| 3 | **Incident Lifecycle Architecture** | Visualize the 5-state workflow and governance gates | All audiences | Medium | States, transitions, rules, timing keys, ticket mapping |

### Runtime / Sequence Diagrams

| # | Diagram Name | Purpose | Audience | Complexity | Components |
|---|-------------|---------|----------|------------|------------|
| 4 | **Incident Creation Sequence Diagram** | End-to-end from UI to Jira/Teams ticket creation | Engineers, Architects | High | User, React, API, Auth, Handler, DB, IntegrationWorker, Jira Plugin, Teams Plugin, PagerDuty |
| 5 | **Incident Update Sequence Diagram** | Show update flow, timeline generation, ticket sync | Engineers | Medium | User, React, API, Handler, DB, Timeline, IntegrationWorker, Jira |
| 6 | **Workflow Engine Diagram** | State transition validation, rule engine, atomic commit | Engineers, Architects | Medium | User, Handler, Workflow Config, Rule Engine, RCA Check, Stakeholder Check, Governance Plugin, DB Transaction, Audit Log |
| 7 | **Teams Integration Sequence Diagram** | Bridge creation, participant addition, group expansion | Engineers | Medium | User, React, API, TeamsPlugin, GraphClient, Graph API, DirectoryPlugin, DB |
| 8 | **Jira Integration Sequence Diagram** | Ticket creation, update, transition, comment sync | Engineers | Medium | IntegrationWorker, JiraPlugin, JiraClient, Jira API, DB |
| 9 | **Directory / People Picker Flow** | User search, group search, member expansion | Engineers | Low | User, React, DirectoryHandler, DirectoryPlugin, GraphClient, Graph API |
| 10 | **Action Item Sync Flow** | Create action item → Jira sub-task → update sync | Engineers | Medium | User, React, API, ActionItemHandler, DB, IntegrationWorker, JiraPlugin |
| 11 | **RCA Flow Diagram** | RCA editing, approval, close-state dependency | Engineers, Product | Low | User, React, RCAHandler, DB, Transition Handler, Rule Engine, Jira Comment |
| 12 | **Summary Generation Flow** | Event → ContextEvent → Summary trigger → AI generation → Storage | Engineers | High | EventService, ContextEvent, SummaryTrigger, SummaryWorker, SummaryService, SummaryPlugin, LLM, Summary Table, Cursor Table |

### Data & Event Diagrams

| # | Diagram Name | Purpose | Audience | Complexity | Components |
|---|-------------|---------|----------|------------|------------|
| 13 | **Database ERD** | All entities, relationships, key fields | Engineers, DBAs | High | Incident, Ticket, Bridge, Timeline, ActionItem, Note, Attachment, Stakeholder, ImportantURL, StateTiming, RCA, Summary, SummaryCursor, ContextEvent, IntegrationJob, AuditLog |
| 14 | **Event Processing Architecture (Current)** | How async jobs and events flow today | Engineers | Medium | DB Outbox, IntegrationWorker, PluginRegistry, Jira, Teams, PagerDuty, ContextEvent, Callback Hooks |
| 15 | **Event Processing Architecture (Target)** | Recommended future state with Kafka/CDC | Architects | Medium | DB Change Data Capture, Kafka, ContextEventTopic, SummaryConsumer, IntegrationWorker |

### Security & Infrastructure Diagrams

| # | Diagram Name | Purpose | Audience | Complexity | Components |
|---|-------------|---------|----------|------------|------------|
| 16 | **Authentication & RBAC Architecture** | Token flow, claims extraction, permission resolution | Engineers, Security | Medium | Browser, Azure AD, MSAL, Bearer Token, Backend, ClaimsParser, RBAC Middleware, Group Permissions |
| 17 | **Plugin Architecture** | How plugins are registered and called | Engineers | Medium | Server, PluginRegistry, TicketingPlugin, BridgePlugin, NotifierPlugin, DirectoryPlugin, SummaryPlugin, GovernanceRule |
| 18 | **Deployment Architecture (Docker)** | Local dev stack | Engineers | Low | docker-compose services: Postgres, MinIO, Kafka, Zookeeper, Ollama, Backend, Frontend |
| 19 | **Deployment Architecture (Kubernetes)** | Production topology | Architects, DevOps | High | Ingress, Frontend Deployment, Backend Deployment, PostgreSQL StatefulSet, MinIO, Kafka Cluster, Workers, ConfigMaps, Secrets, Persistent Volumes |

---

# Phase 9 — Presentation Mode Output

## 9.1 System Architecture (What It Is)

**What it does:** The Incident Management Platform is a workflow-agnostic engine for tracking, coordinating, and resolving operational incidents. It provides a configurable state machine, automated ticket synchronization, real-time meeting bridges, AI-generated summaries, and comprehensive audit trails.

**Why it exists:** To replace ad-hoc incident coordination (spreadsheets, Slack threads, manual Jira updates) with a structured, repeatable, auditable process that enforces governance rules before incidents can be closed.

**Business value:**
- Reduces MTTR through automated bridge creation and stakeholder notification
- Enforces RCA approval before closure, driving organizational learning
- Provides leadership dashboards with real-time incident metrics
- Maintains complete audit trails for compliance and post-mortems

**Technical value:**
- Open-core architecture allows engine reuse across different company workflows
- Plugin system enables integration with any ticketing, bridge, or notification system
- Database-driven async job system ensures reliability without Kafka dependency
- Workflow defined in YAML — no code changes needed for state machine modifications

**Known limitations:**
- Kafka is provisioned but underutilized (events primarily use DB outbox + callbacks)
- Jira integration uses hardcoded API token auth (no OAuth2 for Jira)
- No row-level database security; all data access is application-level
- Summary generation depends on local LLM (Ollama) in dev; production AI provider not clearly defined
- Frontend RBAC is UX-only; backend is the only real enforcement point

**Future improvements:**
- Implement CDC (Debezium) to make Kafka the true event backbone
- Add Jira OAuth2 for multi-tenant Jira support
- Introduce row-level security or tenant isolation for multi-tenant scenarios
- Replace local LLM with managed AI service (OpenAI, Azure OpenAI, or internal AI platform)
- Add real-time WebSocket updates for incident changes

---

## 9.2 Runtime Architecture (What It Does)

**What it does:** Every incident operation follows a predictable pattern: user action → API validation → database transaction → timeline recording → async job creation → audit logging. Background workers execute integration jobs with exponential backoff retry.

**Why it exists:** To ensure that every incident mutation is atomic, observable, and recoverable. The transaction boundary guarantees that incidents are never in a partial state, while async jobs prevent external API failures from blocking user actions.

**Business value:** Users can create incidents instantly; Jira tickets and Teams bridges appear reliably within seconds without manual follow-up.

**Technical value:** The DB outbox pattern gives exactly-once semantics for job creation without distributed transaction complexity. Workers recover automatically from crashes.

**Known limitations:**
- IntegrationWorker polls every 5 seconds — adds latency to external sync
- Job execution is single-threaded per worker instance (no parallel job processing within one worker)
- Max 5 retries with exponential backoff — permanent failures require manual intervention

**Future improvements:**
- Add concurrent worker pool for parallel job execution
- Implement job priority queue (critical notifications before routine updates)
- Add dead-letter queue for permanently failed jobs with alerting

---

## 9.3 Integration Architecture (What It Does)

**What it does:** The platform integrates with Microsoft Teams for bridge creation, Jira for ticket synchronization, Entra ID for directory lookup, and PagerDuty for on-call notifications. All integrations go through a plugin system that isolates external API complexity.

**Why it exists:** Incident management does not work in isolation. Teams need immediate bridges, stakeholders need Jira visibility, and on-call engineers need alerts. The plugin system ensures these integrations are swappable and testable.

**Business value:** Zero manual overhead for creating Jira tickets, Teams meetings, or notifying on-call rotations. Everything is automated from the moment an incident is declared.

**Technical value:** Plugin interfaces are the public API surface. Replacing Teams with Zoom, or Jira with ServiceNow, requires implementing a single interface — no engine changes.

**Known limitations:**
- Teams integration uses app-only flow (client_credentials) — requires a dedicated organizer user
- Jira integration uses basic auth with API token — limited to single user, no impersonation
- Directory plugin and Teams plugin share the same Entra tenant but may use different app registrations
- No caching layer for Graph API calls — repeated group lookups hit the API every time

**Future improvements:**
- Add OAuth2 for Jira (3LO) to support user-impersonated ticket updates
- Implement caching for directory lookups (Redis or in-memory with TTL)
- Add webhook support for Teams meeting events (participant joined, meeting ended)

---

## 9.4 Data Architecture (What It Does)

**What it does:** The platform stores all incident data, metadata, relationships, audit logs, and integration state in PostgreSQL. GORM provides ORM mapping, and JSONB columns offer flexible schema evolution for incident metadata and extended details.

**Why it exists:** Relational data with strict ACID guarantees is critical for incident state, timing records, and audit trails. JSONB allows rapid iteration on incident metadata without schema migrations.

**Business value:** Complete incident history is queryable for compliance, analytics, and recurring issue detection. State timing records provide accurate MTTx metrics.

**Technical value:** The ERD is normalized for core entities (Incident, Bridge, ActionItem) but flexible for metadata (JSONB). This balances query performance with schema agility.

**Known limitations:**
- ContextEvent table grows linearly with incident activity — no retention or archiving strategy
- SummaryCursor table is write-heavy; no partitioning
- Attachments use MinIO object keys but no checksum validation observed

**Future improvements:**
- Implement time-based partitioning for ContextEvent and AuditLog tables
- Add checksum validation for attachments
- Archive closed incident data to cold storage after 90 days

---

## 9.5 Event Architecture (What It Does)

**What it does:** Two event systems coexist: (1) DB-backed outbox for integration jobs, and (2) Kafka for context events. The outbox drives all external API calls reliably. Context events feed the AI summary system.

**Why it exists:** The outbox pattern is proven for reliable job execution. Kafka was intended for decoupled event streaming but is not yet the primary driver.

**Business value:** Integration jobs never get lost. Even if Jira or Teams is down, the job will retry until success or permanent failure.

**Technical value:** The outbox is simpler than distributed transactions. Kafka offers future extensibility for analytics, monitoring, and cross-system event propagation.

**Known limitations:**
- Kafka is not actually driving the summary pipeline today — direct callbacks are
- No schema registry for Kafka messages
- Single Kafka topic with one partition — no horizontal scaling

**Future improvements:**
- Implement Debezium CDC on ContextEvent table → Kafka → SummaryConsumer
- Add schema registry (Confluent Schema Registry or AWS Glue)
- Partition Kafka topics by incident_id for parallel processing

---

## 9.6 Infrastructure Architecture (What It Does)

**What it does:** The platform runs as a containerized Go backend, a React frontend, and a PostgreSQL database. Local development uses Docker Compose. Production is designed for Kubernetes with StatefulSets for data stores and Deployments for stateless services.

**Why it exists:** Containerization ensures consistent environments from local dev to production. Kubernetes provides scalability, rolling deployments, and self-healing for the incident management system — which must be highly available during incidents.

**Business value:** The platform can scale horizontally as incident volume grows. Background workers can be scaled independently from API servers.

**Technical value:** Separation of concerns (frontend, API, workers, data stores) allows independent scaling and maintenance.

**Known limitations:**
- No Kubernetes manifests observed in the repository (must be in a separate repo or managed separately)
- No health check endpoints beyond `/healthz` for backend
- No readiness/liveness probes defined for frontend
- No CDN or caching layer for frontend assets

**Future improvements:**
- Add Kubernetes manifests (Helm chart or Kustomize) to the repo
- Implement health/readiness endpoints for all services
- Add Redis for session caching and directory lookup caching
- Deploy frontend to CDN (CloudFront / Cloudflare)

---

## 9.7 Security Architecture (What It Does)

**What it does:** Authentication is handled via Azure AD (Entra ID) with OAuth2 implicit/authorization code flow. RBAC is group-based, where Entra group membership maps to permissions via an environment-defined JSON configuration.

**Why it exists:** Centralized authentication through Azure AD ensures single sign-on and identity governance. Group-based RBAC aligns with enterprise directory structures.

**Business value:** No separate user database to manage. Access revocation is instant via Azure AD group removal.

**Technical value:** Token-based authentication is stateless. RBAC checks are fast (in-memory map lookup).

**Known limitations:**
- Group permissions loaded from environment JSON — no runtime admin UI to modify permissions
- No fine-grained permissions (e.g., per-incident ownership, per-team isolation)
- Secrets loaded from plain env vars — no Vault integration
- No rate limiting observed on API endpoints
- No Content Security Policy (CSP) headers observed in frontend

**Future improvements:**
- Add admin UI for permission management
- Implement attribute-based access control (ABAC) for team-level isolation
- Integrate with HashiCorp Vault or cloud secret manager
- Add rate limiting per user and per endpoint
- Add CSP headers and security headers (HSTS, X-Frame-Options)

---

# Appendix A: Workflow Configuration

```yaml
name: sprinklr_default
initial_state: investigating

states:
  - investigating
  - mitigating
  - monitoring
  - resolved
  - closed (is_terminal: true)

transitions:
  investigating → mitigating (timing: mitigated_at)
  mitigating → monitoring (timing: monitored_at)
  monitoring → resolved (timing: resolved_at)
  resolved → closed (timing: closed_at)
    rules:
      - rca_approved
      - stakeholder_assigned
      - custom governance rule

timing_labels:
  mitigated_at: MTTM
  monitored_at: MTTS
  resolved_at: MTTR
  closed_at: MTTC

ticket_status_mapping:
  investigating: In Progress
  mitigating: In Progress
  monitoring: In Review
  resolved: Documentation
  closed: Done
```

---

# Appendix B: API Endpoint Summary

| Method | Endpoint | Permission | Description |
|--------|----------|------------|-------------|
| GET | /healthz | — | Health check |
| GET | /api/me | — | Current user + permissions |
| GET | /api/workflow | — | Full workflow config |
| GET | /api/workflow/states | — | List states |
| GET | /api/workflow/transitions | — | List transitions |
| GET | /api/workflow/timing-keys | — | List timing keys |
| GET | /api/form-options | — | Form metadata (unauthenticated) |
| GET | /api/form-options/:category | — | Category-specific options |
| GET | /api/dashboard | incident.list | Dashboard metrics |
| GET | /api/services | incident.create | Service catalog |
| POST | /api/incident | incident.create | Create incident |
| GET | /api/incidents | incident.list | List incidents |
| GET | /api/incidents/:id | incident.read | Get incident |
| PATCH | /api/incidents/:id | incident.update | Update incident |
| POST | /api/incidents/:id/transition | incident.transition | Change state |
| GET | /api/incidents/:id/timeline | incident.read | Get timeline |
| POST | /api/incidents/:id/timeline | incident.update | Add timeline entry |
| PUT | /api/incidents/:id/timeline/:tid | incident.update | Edit timeline |
| DELETE | /api/incidents/:id/timeline/:tid | incident.update | Delete timeline |
| GET | /api/incidents/:id/notes | incident.read | List notes |
| POST | /api/incidents/:id/notes | incident.update | Create note |
| GET | /api/incidents/:id/action-items | incident.read | List action items |
| POST | /api/incidents/:id/action-items | incident.update | Create action item |
| PUT | /api/incidents/:id/action-items/:aid | incident.update | Update action item |
| GET | /api/incidents/:id/bridge | bridge.manage | Get bridge |
| POST | /api/incidents/:id/bridge/participants | bridge.manage | Add participant (legacy) |
| GET | /api/incidents/:id/bridges | bridge.manage | List bridges |
| POST | /api/incidents/:id/bridges | bridge.manage | Create bridge |
| POST | /api/incidents/:id/bridges/:bid/participants | bridge.manage | Add participants |
| POST | /api/incidents/:id/bridges/:bid/groups | bridge.manage | Add groups |
| GET | /api/incidents/:id/bridges/:bid/participants | bridge.manage | Get participants |
| GET | /api/incidents/:id/rca | incident.read | Get RCA |
| PATCH | /api/incidents/:id/rca | incident.update | Update RCA |
| POST | /api/incidents/:id/rca/approve | incident.update | Approve RCA |
| GET | /api/incidents/:id/summary | incident.read | Get AI summary |
| GET | /api/incidents/:id/state-timings | incident.read | Get state timings |
| POST | /api/incidents/:id/state-timings | incident.update | Upsert state timing |
| POST | /api/incidents/:id/attachments | incident.update | Upload attachment |
| GET | /api/incidents/:id/attachments | incident.read | List attachments |
| GET | /api/attachments/:id/download | incident.read | Download attachment |
| DELETE | /api/attachments/:id | incident.update | Delete attachment |
| GET | /api/users/search | incident.read | Search users (people picker) |
| GET | /api/directory/users/search | incident.read | Directory user search |
| GET | /api/directory/groups/search | bridge.manage | Directory group search |
| GET | /api/directory/groups/:id/members | bridge.manage | Group members |
| POST | /api/incidents/:id/stakeholders | incident.update | Add stakeholders |
| DELETE | /api/incidents/:id/stakeholders/:uid | incident.update | Remove stakeholder |
| GET | /api/incidents/:id/stakeholders | incident.read | List stakeholders |

---

*End of Architecture Audit Document*
