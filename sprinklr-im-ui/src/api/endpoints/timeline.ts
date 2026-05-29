import { request } from "../client";
import { CreateTimelineEntryRequest, TimelineResponse } from "../../types/timeline";

export async function addTimelineEntry(incidentId: string, payload: CreateTimelineEntryRequest): Promise<void> {
  await request<void>(`/api/incidents/${incidentId}/timeline`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function getTimeline(incidentId: string): Promise<TimelineResponse["entries"]> {
  const response = await request<TimelineResponse>(`/api/incidents/${incidentId}/timeline`, {
    method: "GET",
  });
  return response.entries;
}
