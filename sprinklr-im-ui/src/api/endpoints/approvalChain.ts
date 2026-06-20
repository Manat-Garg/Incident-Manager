import { request } from "../client";

export interface ChainOwner {
  userId: string;
  displayName: string;
  email: string;
}

export interface ApprovalLevel {
  level: number;
  owners: ChainOwner[];
  approved: boolean;
  approvedBy?: string;
  approvedByName?: string;
  approvedAt?: string;
}

export interface ApprovalChain {
  levels: ApprovalLevel[];
  pendingLevel: number; // lowest approvable-but-unapproved level; 0 if none
  highestLevel: number;
  highestApproved: boolean;
  incidentClosed: boolean;
  editedPending: boolean;
}

export interface AddOwnerEntry {
  userId: string;
  displayName: string;
  email: string;
}

export async function getApprovalChain(incidentId: string): Promise<ApprovalChain> {
  return request<ApprovalChain>(`/api/incidents/${incidentId}/approval-chain`, { method: "GET" });
}

export async function addApprovalLevel(incidentId: string): Promise<{ level: number }> {
  return request<{ level: number }>(`/api/incidents/${incidentId}/approval-levels`, { method: "POST" });
}

export async function removeApprovalLevel(incidentId: string, level: number): Promise<void> {
  return request<void>(`/api/incidents/${incidentId}/approval-levels/${level}`, { method: "DELETE" });
}

export async function addLevelOwners(
  incidentId: string,
  level: number,
  users: AddOwnerEntry[],
): Promise<{ owners: ChainOwner[] }> {
  return request<{ owners: ChainOwner[] }>(
    `/api/incidents/${incidentId}/approval-levels/${level}/owners`,
    { method: "POST", body: JSON.stringify({ users }) },
  );
}

export async function removeChainOwner(incidentId: string, userId: string): Promise<void> {
  return request<void>(`/api/incidents/${incidentId}/approval-owners/${userId}`, { method: "DELETE" });
}

export async function approveLevel(
  incidentId: string,
  level: number,
): Promise<{ approved: boolean; level: number; is_highest: boolean; chain: ApprovalChain }> {
  return request(`/api/incidents/${incidentId}/approval-levels/${level}/approve`, { method: "POST" });
}
