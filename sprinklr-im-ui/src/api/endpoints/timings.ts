import { request } from "../client";
import { StateTimingsResponse, StateTimingRecord } from "../../types/timeline";

/**
 * Fetch normalized state timing records from backend.
 */
export async function getStateTimings(incidentId: string): Promise<StateTimingRecord[]> {
  const response = await request<StateTimingsResponse>(`/api/incidents/${incidentId}/state-timings`, {
    method: "GET",
  });
  return response.state_timings ?? [];
}

/**
 * Upsert a state timing entry (creates if not exists, updates if exists).
 * POST /api/incidents/:id/state-timings
 */
export async function upsertStateTiming(
  incidentId: string,
  payload: { state: string; entered_at: string; exited_at?: string }
): Promise<StateTimingRecord> {
  return request<StateTimingRecord>(`/api/incidents/${incidentId}/state-timings`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}
