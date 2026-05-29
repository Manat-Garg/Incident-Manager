import { request } from "../client";
import {
  AddParticipantsRequest,
  AssignRoleRequest,
  Participant,
  ParticipantsResponse,
} from "../../types/participant";

export async function addParticipants(
  incidentId: string,
  payload: AddParticipantsRequest
): Promise<ParticipantsResponse> {
  return request<ParticipantsResponse>(`/api/incidents/${incidentId}/participants`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function listParticipants(incidentId: string): Promise<Participant[]> {
  const response = await request<ParticipantsResponse>(`/api/incidents/${incidentId}/participants`, {
    method: "GET",
  });
  return response.participants;
}

export async function assignRoleToParticipant(
  incidentId: string,
  payload: AssignRoleRequest
): Promise<Participant> {
  return request<Participant>(`/api/incidents/${incidentId}/participant`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}
