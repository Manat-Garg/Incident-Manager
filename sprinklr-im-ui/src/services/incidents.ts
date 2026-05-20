import {

  CreateIncidentInput,
  CreateIncidentRequest,
  CustomerIncidentListResponse,
  Incident,
  IncidentListQuery,
  IncidentListResponse,
  IncidentSeverity,
  UpdateIncidentRequest,
  WorkflowStatesResponse,
  WorkflowTimingKeysResponse,
  WorkflowTransitionsResponse,
} from "../types/incident";
import {
  AddParticipantsRequest,
  AssignRoleRequest,
  Participant,
  ParticipantsResponse,
} from "../types/participant";
import { RCA, UpdateRCARequest } from "../types/rca";
import {
  CreateTimelineEntryRequest,
  SetTimingRequest,
  TimelineResponse,
  TimingsResponse,
} from "../types/timeline";

const IM_CORE_BASE_URL =
  (import.meta.env.VITE_IM_CORE_BASE_URL as string | undefined)?.replace(/\/$/, "") || "";

let accessToken: string | null = null;

export function setAccessToken(token: string | null) {
  accessToken = token;
}


export type CustomerIncidentHistoryQuery = {
  severity?: string;
  state?: string;
  from?: string;
  to?: string;
};

export type ActionItemInput = {
  description: string;
  assigned_to: string;
  due_date: string;
};

export type ActionItem = ActionItemInput & {
  jiraUrl?: string;
  status?: string;
};

function buildUrl(path: string, query?: Record<string, string | undefined> | undefined): string {
  const base = `${IM_CORE_BASE_URL}${path}`;
  if (!query) {
    return base;
  }

  const search = new URLSearchParams();
  Object.entries(query).forEach(([key, value]) => {
    if (value) {
      search.set(key, value);
    }
  });

  const encoded = search.toString();
  return encoded ? `${base}?${encoded}` : base;
}

async function request<T>(
  path: string,
  init?: RequestInit,
  query?: Record<string, string | undefined> | undefined
): Promise<T> {
  const storedToken = localStorage.getItem("access_token");
  const tokenForRequest = accessToken || storedToken;

  const response = await fetch(buildUrl(path, query), {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(tokenForRequest ? { Authorization: `Bearer ${tokenForRequest}` } : {}),
      ...(init?.headers ?? {}),
    },
  });

  if (!response.ok) {
    const errorText = await response.text();
    throw new Error(errorText || `Request failed: ${response.status}`);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json() as Promise<T>;
}

function toCreateIncidentRequest(
  input: CreateIncidentInput
): CreateIncidentRequest {
  const bridge =
    input.bridge && input.bridge.mode !== "none"
      ? {
        provider: input.bridge.provider || "teams",
        mode: input.bridge.mode,
        bridge_id:
          input.bridge.mode === "existing"
            ? input.bridge.bridge_id
            : undefined,
        name: input.bridge.name,
      }
      : undefined;

  const payload = {
    title: input.title.trim(),

    description: input.description?.trim() || "",

    severity: input.severity,

    service: input.service,

    workflow: input.workflow ?? {
      name: "default",
    },

    customer: input.customer,

    assignment: input.assignment,

    bridge,

    important_urls: input.important_urls?.filter(Boolean),

    extended_details: input.extended_details,

    time_to_detect: input.time_to_detect,
  };

  return payload;
}


export async function getWorkflowStates(): Promise<string[]> {
  const payload = await request<WorkflowStatesResponse>("/api/workflow/states", { method: "GET" });
  return payload.states;
}

export async function getWorkflowTransitions(): Promise<WorkflowTransitionsResponse["transitions"]> {
  const payload = await request<WorkflowTransitionsResponse>("/api/workflow/transitions", { method: "GET" });
  return payload.transitions;
}

export async function getWorkflowTimingKeys(): Promise<string[]> {
  const payload = await request<WorkflowTimingKeysResponse>("/api/workflow/timing-keys", { method: "GET" });
  return payload.timing_keys;
}

export async function createIncidentFromContract(payload: CreateIncidentRequest): Promise<Incident> {
  return request<Incident>("/api/incident", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function createIncident(input: CreateIncidentInput): Promise<Incident> {
  return createIncidentFromContract(toCreateIncidentRequest(input));
}

export async function getIncidents(filters?: IncidentListQuery): Promise<Incident[]> {
  const response = await request<IncidentListResponse>(
    "/api/incidents",
    { method: "GET" },
    filters as Record<string, string | undefined> | undefined
  );
  return response.incidents;
}

export async function getIncidentById(incidentId: string): Promise<Incident> {
  return request<Incident>(`/api/incidents/${incidentId}`, { method: "GET" });
}

export async function updateIncident(incidentId: string, patch: UpdateIncidentRequest): Promise<Incident> {
  return request<Incident>(`/api/incidents/${incidentId}`, {
    method: "PATCH",
    body: JSON.stringify(patch),
  });
}

export async function addParticipants(incidentId: string, payload: AddParticipantsRequest): Promise<ParticipantsResponse> {
  return request<ParticipantsResponse>(`/api/incidents/${incidentId}/participants`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function listParticipants(incidentId: string): Promise<Participant[]> {
  const response = await request<ParticipantsResponse>(`/api/incidents/${incidentId}/participants`, { method: "GET" });
  return response.participants;
}

export async function assignRoleToParticipant(incidentId: string, payload: AssignRoleRequest): Promise<Participant> {
  return request<Participant>(`/api/incidents/${incidentId}/participant`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function addTimelineEntry(incidentId: string, payload: CreateTimelineEntryRequest): Promise<void> {
  await request<void>(`/api/incidents/${incidentId}/timeline`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function getTimeline(incidentId: string): Promise<TimelineResponse["entries"]> {
  const response = await request<TimelineResponse>(`/api/incidents/${incidentId}/timeline`, { method: "GET" });
  return response.entries;
}

export async function recordTiming(incidentId: string, payload: SetTimingRequest): Promise<void> {
  await request<void>(`/api/incidents/${incidentId}/timings`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function getTimings(incidentId: string): Promise<TimingsResponse["timings"]> {
  const response = await request<TimingsResponse>(`/api/incidents/${incidentId}/timings`, { method: "GET" });
  return response.timings;
}

export async function getRCA(incidentId: string): Promise<RCA> {
  return request<RCA>(`/api/incidents/${incidentId}/rca`, { method: "GET" });
}

export async function updateOrApproveRCA(incidentId: string, payload: UpdateRCARequest): Promise<RCA> {
  return request<RCA>(`/api/incidents/${incidentId}/rca`, {
    method: "PATCH",
    body: JSON.stringify(payload),
  });
}

export async function createActionItems(incidentId: string, action_items: ActionItemInput[]): Promise<void> {
  await request<void>(`/api/incidents/${incidentId}/action-items`, {
    method: "POST",
    body: JSON.stringify({ action_items }),
  });
}

export async function listActionItems(incidentId: string): Promise<ActionItem[]> {
  const response = await request<{ action_items: ActionItem[] }>(`/api/incidents/${incidentId}/action-items`, {
    method: "GET",
  });
  return response.action_items;
}

export async function updateActionItem(actionItemId: string, patch: Partial<ActionItem>): Promise<void> {
  await request<void>(`/api/action-items/${actionItemId}`, {
    method: "PATCH",
    body: JSON.stringify(patch),
  });
}

export async function getCustomerIncidentHistory(
  customerId: string,
  filters?: CustomerIncidentHistoryQuery
): Promise<CustomerIncidentListResponse["incidents"]> {
  const response = await request<CustomerIncidentListResponse>(
    `/api/customers/${customerId}/incidents`,
    { method: "GET" },
    filters
  );
  return response.incidents;
}
