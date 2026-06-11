import { request } from "../client";
import type { DashboardResponse } from "../../types/dashboard";

export async function getDashboard(days?: number): Promise<DashboardResponse> {
  const query: Record<string, string | undefined> = {};
  if (days) {
    query.days = String(days);
  }
  return request<DashboardResponse>("/api/dashboard", { method: "GET" }, query);
}
