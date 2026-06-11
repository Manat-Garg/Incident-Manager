import { request } from "../client";
import { ActionItem, ActionItemInput } from "../../types/actionItem";

export async function createActionItem(incidentId: string, payload: ActionItemInput): Promise<ActionItem> {
  return request<ActionItem>(`/api/incidents/${incidentId}/action-items`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function listActionItems(incidentId: string): Promise<ActionItem[]> {
  const response = await request<{ action_items: ActionItem[] }>(`/api/incidents/${incidentId}/action-items`, {
    method: "GET",
  });
  return response.action_items;
}

export async function updateActionItem(incidentId: string, actionItemId: string, payload: Partial<ActionItemInput> & { status?: string }): Promise<ActionItem> {
  return request<ActionItem>(`/api/incidents/${incidentId}/action-items/${actionItemId}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}
