# Decision log

## 2026-04-21 — Core architecture

- OSS strategy: Open Core. im-core is OSS, sprinklr-im is proprietary.
- Dependency model not fork: sprinklr-im imports im-core as a Go module.
- Workflow config drives lifecycle — no hardcoded state names in engine code.
- current_state is TEXT not a DB enum.
- Timing uses key-value table (incident_timings), not fixed MTTD/MTTA columns.
- 7 plugin contracts: Bridge, RCAProvider, Notifier, Ticketing,
  CustomerContext, GovernanceRule, Worker.
- Jira plugin failure must not block incident transitions.