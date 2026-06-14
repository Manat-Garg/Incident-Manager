import { request } from "../client";
import type {
  Bridge,
  CreateBridgeInput,
  AddParticipantsInput,
  AddGroupsInput,
  ParticipantResult,
  MeetingParticipant,
} from "../../types/bridge";

export async function getIncidentBridges(incidentId: string): Promise<{ bridges: Bridge[] }> {
  return request<{ bridges: Bridge[] }>(`/api/incidents/${incidentId}/bridges`, { method: "GET" });
}

export async function createBridge(
  incidentId: string,
  input: CreateBridgeInput
): Promise<Bridge> {
  return request<Bridge>(`/api/incidents/${incidentId}/bridges`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function addBridgeParticipants(
  incidentId: string,
  bridgeId: string,
  input: AddParticipantsInput
): Promise<ParticipantResult> {
  return request<ParticipantResult>(`/api/incidents/${incidentId}/bridges/${bridgeId}/participants`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function addBridgeGroups(
  incidentId: string,
  bridgeId: string,
  input: AddGroupsInput
): Promise<ParticipantResult> {
  return request<ParticipantResult>(`/api/incidents/${incidentId}/bridges/${bridgeId}/groups`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function getBridgeParticipants(incidentId: string, bridgeId: string): Promise<{ participants: MeetingParticipant[] }> {
  return request<{ participants: MeetingParticipant[] }>(`/api/incidents/${incidentId}/bridges/${bridgeId}/participants`, { method: "GET" });
}
