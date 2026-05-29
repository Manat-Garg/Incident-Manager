import { request } from "../client";
import { RCA, UpdateRCARequest } from "../../types/rca";

export async function getRCA(incidentId: string): Promise<RCA> {
  return request<RCA>(`/api/incidents/${incidentId}/rca`, { method: "GET" });
}

export async function updateOrApproveRCA(incidentId: string, payload: UpdateRCARequest): Promise<RCA> {
  return request<RCA>(`/api/incidents/${incidentId}/rca`, {
    method: "PATCH",
    body: JSON.stringify(payload),
  });
}
