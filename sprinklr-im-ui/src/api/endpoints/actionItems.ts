import { request } from "../client";
import { ActionItem, ActionItemInput } from "../../types/actionItem";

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
