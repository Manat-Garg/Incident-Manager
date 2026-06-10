import { request } from "../client";

export interface Stakeholder {
  id: string;
  displayName: string;
  email: string;
  addedBy: string;
  addedAt: string;
}

export interface AddStakeholderEntry {
  userId: string;
  displayName: string;
  email: string;
}

export interface AddStakeholdersRequest {
  users: AddStakeholderEntry[];
}

export interface StakeholdersResponse {
  stakeholders: Stakeholder[];
}

export async function addStakeholders(
  incidentId: string,
  payload: AddStakeholdersRequest
): Promise<StakeholdersResponse> {
  return request<StakeholdersResponse>(`/api/incidents/${incidentId}/stakeholders`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function removeStakeholder(
  incidentId: string,
  userId: string
): Promise<void> {
  return request<void>(`/api/incidents/${incidentId}/stakeholders/${userId}`, {
    method: "DELETE",
  });
}

export async function listStakeholders(incidentId: string): Promise<Stakeholder[]> {
  const response = await request<StakeholdersResponse>(`/api/incidents/${incidentId}/stakeholders`, {
    method: "GET",
  });
  return response.stakeholders ?? [];
}
