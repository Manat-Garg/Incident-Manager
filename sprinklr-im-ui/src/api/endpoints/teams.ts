import { request } from "../client";

export async function getTeams(): Promise<string[]> {
  return request<string[]>("/api/teams", { method: "GET" });
}
