import { request } from "../client";
import type { IncidentSummaryResponse } from "../../types/summary";

export async function getIncidentSummary(incidentId: string): Promise<IncidentSummaryResponse> {
  return request<IncidentSummaryResponse>(`/api/incidents/${incidentId}/summary`, { method: "GET" });
}
