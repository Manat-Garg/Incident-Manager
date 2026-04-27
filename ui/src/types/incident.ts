export type IncidentSeverity = "P0" | "P1" | "P2" | "P3" | "P4" | string;

export type IncidentState = string;

export interface IncidentParticipantRef {
  participant_id: string;
  name: string;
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
  attachments: string[];
  jiraUrl?: string;
  participants: IncidentParticipantRef[];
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
  mode: string;
  provider: string;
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
  workflow: WorkflowRef;
  customer?: CustomerRef;
  assignment?: AssignmentRef;
  bridge?: BridgeRef;
  attachments?: AttachmentInput[];
  metadata?: Record<string, unknown>;
}

export interface UpdateIncidentRequest {
  title?: string;
  description?: string;
  severity?: IncidentSeverity;
}

export interface IncidentListQuery {
  severity?: string;
  state?: string;
  customer_id?: string;
  participant_id?: string;
  created_from?: string;
  created_to?: string;
}

export interface IncidentListResponse {
  incidents: Incident[];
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

export interface CustomerIncident extends Omit<Incident, "jiraUrl" | "participants"> {}

export interface CustomerIncidentListResponse {
  incidents: CustomerIncident[];
}