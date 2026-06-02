import { request } from "../client";
import { CreateTimelineEntryRequest, TimelineResponse, TimelineEntry } from "../../types/timeline";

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
  return response.entries ?? [];
}

export async function updateTimelineEntry(
  incidentId: string,
  timelineId: string,
  payload: Partial<CreateTimelineEntryRequest>
): Promise<TimelineEntry> {
  return request<TimelineEntry>(`/api/incidents/${incidentId}/timeline/${timelineId}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function deleteTimelineEntry(incidentId: string, timelineId: string): Promise<void> {
  await request<void>(`/api/incidents/${incidentId}/timeline/${timelineId}`, {
    method: "DELETE",
  });
}
