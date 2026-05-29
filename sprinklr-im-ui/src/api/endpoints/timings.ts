import { request } from "../client";
import { SetTimingRequest, TimingsResponse } from "../../types/timeline";

export async function recordTiming(incidentId: string, payload: SetTimingRequest): Promise<void> {
  await request<void>(`/api/incidents/${incidentId}/timings`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function getTimings(incidentId: string): Promise<TimingsResponse["timings"]> {
  const response = await request<TimingsResponse>(`/api/incidents/${incidentId}/timings`, {
    method: "GET",
  });
  return response.timings;
}
