# CSO CSV Import Runbook

Use `cso_seed` to validate or import Jira CSO CSV exports.

## Prerequisites

- Run commands from the repository root.
- Ensure `.env` exists and contains DB settings plus `JIRA_BASE_URL`.
- Start Postgres before running `import` or `reimport`.
- The command does not create sidecar error files.

## Validate Only

Validate parses and maps the CSV without writing to the database.

```bash
go run ./sprinklr-im/cmd/cso_seed --csv data.csv
```

Validate a smaller subset:

```bash
go run ./sprinklr-im/cmd/cso_seed --csv data.csv --limit 25
```

## First Import

Create parent incidents, Jira tickets, bridges, important URLs, timings, RCA rows, stakeholders, and subtask action items.

```bash
go run ./sprinklr-im/cmd/cso_seed --csv data.csv --mode import
```

Import mode skips parent incidents that already exist by Jira ticket/source issue key. Existing subtask action items are skipped by `incident_id + external_ticket_id`.

## Reimport

Use reimport after mapper fixes or CSV corrections. Parent incidents are updated, import-owned child rows are refreshed, and existing subtask action items are updated.

```bash
go run ./sprinklr-im/cmd/cso_seed --csv data.csv --mode reimport
```

## Useful Options

```bash
--csv <path>          Required CSV path
--mode validate      Default; no DB writes
--mode import        Create new import rows
--mode reimport      Update existing import rows
--dry-run            No DB writes
--limit <n>          Process first n rows only
--batch-id <id>      Optional import batch ID
```

## Quick Verification SQL

```sql
SELECT COUNT(*) FROM incidents;
SELECT COUNT(*) FROM tickets;
SELECT COUNT(*) FROM incident_bridges;
SELECT COUNT(*) FROM important_urls;
SELECT COUNT(*) FROM state_timings;
SELECT COUNT(*) FROM timeline_entries;
SELECT COUNT(*) FROM incident_notes;
SELECT COUNT(*) FROM action_items;
SELECT COUNT(*) FROM incident_stakeholders;
```

Check parent Jira tickets:

```sql
SELECT i.display_id, t.plugin_name, t.external_id, t.external_url
FROM incidents i
JOIN tickets t ON t.incident_id = i.id
ORDER BY i.created_at DESC;
```

Check subtask action items:

```sql
SELECT i.display_id, ai.title, ai.status, ai.assignee, ai.external_ticket_id
FROM incidents i
JOIN action_items ai ON ai.incident_id = i.id
ORDER BY i.display_id, ai.created_at;
```

Check imported metadata shape:

```sql
SELECT display_id, metadata->'extended_details'
FROM incidents
ORDER BY created_at DESC
LIMIT 10;
```
