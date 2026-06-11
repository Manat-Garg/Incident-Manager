import { request } from "../client";
import type { BridgeGroup, BridgeGroupDetail, BridgeGroupMember, CreateGroupRequest, AddMembersRequest } from "../../types/bridgeGroups";

export async function listGroups(): Promise<{ groups: BridgeGroup[] }> {
  return request<{ groups: BridgeGroup[] }>("/api/groups", { method: "GET" });
}

export async function getGroup(id: string): Promise<BridgeGroupDetail> {
  return request<BridgeGroupDetail>(`/api/groups/${id}`, { method: "GET" });
}

export async function createGroup(payload: CreateGroupRequest): Promise<BridgeGroupDetail> {
  return request<BridgeGroupDetail>("/api/groups", { method: "POST", body: JSON.stringify(payload) });
}

export async function updateGroup(id: string, payload: { name: string }): Promise<BridgeGroupDetail> {
  return request<BridgeGroupDetail>(`/api/groups/${id}`, { method: "PUT", body: JSON.stringify(payload) });
}

export async function deleteGroup(id: string): Promise<void> {
  return request<void>(`/api/groups/${id}`, { method: "DELETE" });
}

export async function addMembers(groupId: string, payload: AddMembersRequest): Promise<{ members: BridgeGroupMember[] }> {
  return request<{ members: BridgeGroupMember[] }>(`/api/groups/${groupId}/members`, { method: "POST", body: JSON.stringify(payload) });
}

export async function removeMember(groupId: string, memberId: string): Promise<void> {
  return request<void>(`/api/groups/${groupId}/members/${memberId}`, { method: "DELETE" });
}
