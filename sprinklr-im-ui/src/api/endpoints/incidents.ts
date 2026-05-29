import { request } from "../client";
import { toCreateIncidentRequest } from "../adapters/incidents";
import {
  CreateIncidentInput,
  CreateIncidentRequest,
  Incident,
  IncidentListQuery,
  IncidentListResponse,
  UpdateIncidentRequest,
} from "../../types/incident";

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

/**
 * Transition an incident to a new workflow state.
 * Backend owns workflow validation, timing key application, and audit logging.
 */
export async function transitionIncident(incidentId: string, payload: { to: string, note?: string }): Promise<Incident> {
  return request<Incident>(`/api/incidents/${incidentId}/transition`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}
