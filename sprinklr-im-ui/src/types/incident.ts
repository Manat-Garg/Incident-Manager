import type { Attachment } from "./attachment";
import type { StateTimingRecord as StateTimingRecordBase } from "./timeline";
import type { Note } from "./note";

// Re-export for convenience
export type { StateTimingRecordBase as StateTimingRecord };

export type IncidentSeverity =
  | "SEV0"
  | "SEV1"
  | "SEV2"
  | "SEV3";

export type IncidentState = string;

export interface IncidentParticipantRef {
  participant_id: string;
  name: string;
}

export type BridgeMode =
  | "none"
  | "create"
  | "existing";

/** Normalized Important URL record from backend */
export interface ImportantUrlRecord {
  id: string;
  incident_id: string;
  title?: string;
  url: string;
  created_at: string;
  updated_at: string;
}

/** Frontend URL item with title */
export interface ImportantUrlItem {
  id?: string;
  title?: string;
  url: string;
}
export type IntegrationJobStatus = "pending" | "running" | "completed" | "failed";

export interface IntegrationJobRecord {
  id: string;
  incident_id: string;
  type: string;
  provider: string;
  status: IntegrationJobStatus;
  attempts: number;
  last_error?: string;
  next_retry_at?: string | null;
  metadata?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface Incident {
  id: string;
  title: string;
  description: string;
  severity: IncidentSeverity;
  state: IncidentState;
  rca_approved: boolean;
  created_at: string;
  updated_at: string;
  bridgeUrl?: string;
  attachments: Attachment[];
  jiraUrl?: string;
  participants: IncidentParticipantRef[];

  /** Extended fields present on detail responses */
  importantUrls?: ImportantUrlItem[];
  /** Normalized important URL records (preferred over string[]) */
  importantUrlRecords?: ImportantUrlRecord[];
  /** Normalized state timing records from backend */
  stateTimingRecords?: StateTimingRecordBase[];
  /** Notes associated with this incident */
  notes?: Note[];
  displayId?: string;
  service?: string;
  team?: string;
  affectedUsers?: string;
  integrationJobs?: IntegrationJobRecord[];
  oncallStatus?: "pending" | "running" | "synced" | "failed" | "not_linked";
}

export interface WorkflowRef {
  name: string;
}

export interface CustomerRef {
  customer_id: string;
}

export interface AssignmentRef {
  team_id: string;
  incident_commander?: string;
}

export interface BridgeRef {
  provider?: string;
  mode: string;
  bridge_id: string;
}

export interface AttachmentInput {
  type: string;
  label: string;
  url: string;
}

export interface CreateIncidentRequest {
  title: string;
  description: string;
  severity: IncidentSeverity;

  service?: string;

  workflow: {
    name: string;
  };

  customer?: {
    customer_id: string;
  };

  assignment?: {
    team_id: string;
    incident_commander?: string;
  };

  bridges?: {
    provider?: string;
    mode: string;
    bridge_id?: string;
    name?: string;
  }[];

  important_urls?: string[];

  extended_details?: {
    assignee?: string;

    functional_solutions?: string[];

    causes?: string[];

    customers?: string[];

    impacted_environments?: string[];

    regions?: string[];

    source_of_requests?: string[];

    components?: string[];

    attachments?: {
      name: string;
      url: string;
    }[];

    additional_notes?: string;
  };

  time_to_detect?: string;
}

export interface UpdateIncidentRequest {
  title?: string;
  description?: string;
  severity?: IncidentSeverity;
}

export interface IncidentListQuery {
  [key: string]: string | number | undefined;
  q?: string | number;
  severity?: string | number;
  state?: string | number;
  service?: string | number;
  team?: string | number;
  customer_id?: string | number;
  participant_id?: string | number;
  created_from?: string | number;
  created_to?: string | number;
  page?: string | number;
  page_size?: string | number;
}

export interface IncidentListResponse {
  incidents: Incident[];
  page: number;
  page_size: number;
  total: number;
  total_pages: number;
  status_counts?: Record<string, number>;
}

export interface WorkflowStatesResponse {
  states: string[];
}

export interface WorkflowTransition {
  from: string;
  to: string;
}

export interface WorkflowTransitionsResponse {
  transitions: WorkflowTransition[];
}

export interface WorkflowTimingKeysResponse {
  timing_keys: string[];
}

export interface CustomerIncident extends Omit<Incident, "jiraUrl" | "participants"> {
  /** Snake-case fields as returned by the customer incident-history endpoint. */
  display_id?: string;
  service?: string;
  /** The endpoint returns the workflow state as `current_state` (Go json tag). */
  current_state?: string;
}

export interface CustomerIncidentListResponse {
  incidents: CustomerIncident[];
}

export type IncidentDetailApi = Incident & {
  display_id?: string;
  current_state?: string;
  service?: string;
  team?: string;

  /** Normalized important URLs from backend */
  important_urls?: ImportantUrlRecord[];
  /** Normalized state timing records from backend */
  state_timing_records?: StateTimingRecordBase[];
  /** Notes from backend */
  notes?: Note[];
  integration_jobs?: IntegrationJobRecord[];

  metadata?: {
    bridge?: {
      bridge_id?: string;
      mode?: string;
      name?: string;
    };

    important_urls?: string[];

    incident_commander?: string;

    extended_details?: {
      additional_notes?: string;
      assignee?: string;

      attachments?: {
        name: string;
        url: string;
      }[];

      causes?: string[];
      components?: string[];
      customers?: string[];
      functional_solutions?: string[];
      impacted_environments?: string[];
      regions?: string[];
      source_of_requests?: string[];
    };
  };

  tickets?: {
    external_id?: string;
    external_url?: string;
  }[];

  bridges?: {
    id: string;
    title: string;
    provider: string;
    url: string;
    purpose?: string;
    active: boolean;
    started_at: string;
    ended_at?: string;
    participants?: {
      participant_id: string;
      name: string;
      joined_at: string;
    }[];
  }[];
};

export type CreateIncidentInput = {
  title: string;
  description?: string;
  severity: IncidentSeverity;

  service?: string;

  workflow?: {
    name: string;
  };

  customer?: {
    customer_id: string;
  };

  assignment?: {
    team_id: string;
    incident_commander?: string;
  };

  bridge?: {
    provider?: string;
    mode: "none" | "create" | "existing";
    bridge_id?: string;
    name?: string;
  };

  important_urls?: string[];

  extended_details?: {
    assignee?: string;

    functional_solutions?: string[];

    causes?: string[];

    customers?: string[];

    impacted_environments?: string[];

    regions?: string[];

    source_of_requests?: string[];

    components?: string[];

    attachments?: {
      name: string;
      url: string;
    }[];

    additional_notes?: string;
  };

  time_to_detect?: string;
};
