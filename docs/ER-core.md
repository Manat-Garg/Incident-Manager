# Core ER Diagram – Incident Management Platform

This document defines the authoritative Entity–Relationship (ER) model
for the Incident Management platform.

CSO (Critical System Outage) is the system of record. All lifecycle rules,
closure requirements, and learning artifacts are enforced around CSO.


The model is intentionally CSO‑centric and encodes:
- Governance and ownership
- Multi‑customer impact
- Incident execution
- Collaboration via bridges
- Timeline evidence
- Timing metrics and auditability
- RCA and preventive actions
- Downstream Jira synchronization




# Core & Extended ER Model

```mermaid
erDiagram

    %% =========================
    %% CUSTOMER TO CSO (MANY TO MANY)
    %% =========================
    CUSTOMER ||--o{ CUSTOMER_CSO : impacted_by
    CSO ||--o{ CUSTOMER_CSO : impacts

    %% =========================
    %% CSO CORE OWNERSHIP
    %% =========================
    CSO ||--|| INCIDENT : governs
    CSO ||--o{ STAKEHOLDER : has
    CSO ||--o{ TIMELINE_EVENT : records
    CSO ||--|| RCA : requires
    RCA ||--o{ ACTION_ITEM : produces
    CSO ||--o| JIRA_ISSUE : syncs_with

    %% =========================
    %% BRIDGE AND PARTICIPATION
    %% =========================
    CSO ||--o{ CSO_BRIDGE : coordinated_on
    BRIDGE ||--o{ CSO_BRIDGE : reused_by
    BRIDGE ||--o{ PARTICIPANT : includes
    PARTICIPANT }o--|| USER : is
    PARTICIPANT ||--o{ TIMELINE_EVENT : generates

    %% =========================
    %% TIMING MANAGEMENT
    %% =========================
    CSO ||--o{ TIMING_METRIC : tracks
    TIMING_METRIC ||--o{ TIMING_EDIT : edited_by
    TIMING_EDIT }o--|| USER : performed_by

    %% =========================
    %% ENTITIES
    %% =========================
    CUSTOMER {
        string customer_id PK
        string name
        string plan_type
        string csm_name
        datetime created_at
        datetime updated_at
    }

    CSO {
        string cso_id PK
        string title
        string severity
        string status
        text description
        string created_by
        datetime created_at
        datetime updated_at
    }

    CUSTOMER_CSO {
        string id PK
        string customer_id FK
        string cso_id FK
        string impact_type
        datetime impact_start
        datetime impact_end
    }

    INCIDENT {
        string incident_id PK
        string cso_id FK
        string service
        string team
        string region
        string current_status
        datetime created_at
        datetime updated_at
    }

    STAKEHOLDER {
        string stakeholder_id PK
        string cso_id FK
        string user_id
        string role
        datetime added_at
    }

    BRIDGE {
        string bridge_id PK
        string platform
        string meeting_id
        boolean is_active
        datetime created_at
        datetime ended_at
    }

    CSO_BRIDGE {
        string id PK
        string cso_id FK
        string bridge_id FK
        datetime joined_at
        datetime left_at
    }

    PARTICIPANT {
        string participant_id PK
        string bridge_id FK
        string user_id FK
        string role
        datetime joined_at
        datetime left_at
    }

    USER {
        string user_id PK
        string display_name
        string role_type
    }

    TIMELINE_EVENT {
        string event_id PK
        string cso_id FK
        string participant_id FK
        string event_type
        text message
        datetime created_at
    }

    TIMING_METRIC {
        string metric_id PK
        string cso_id FK
        string metric_key
        datetime recorded_at
        boolean locked
    }

    TIMING_EDIT {
        string edit_id PK
        string metric_id FK
        datetime old_value
        datetime new_value
        datetime edited_at
    }

    RCA {
        string rca_id PK
        string cso_id FK
        string status
        text executive_summary
        text root_cause
        text contributing_factors
        text impact_summary
        datetime generated_at
        datetime approved_at
    }

    ACTION_ITEM {
        string action_item_id PK
        string rca_id FK
        text description
        string owner
        string priority
        date due_date
        string status
        string jira_task_id
    }

    JIRA_ISSUE {
        string jira_id PK
        string cso_id FK
        string jira_key
        string jira_status
        datetime synced_at
    }