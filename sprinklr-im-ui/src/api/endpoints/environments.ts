import { request } from "../client";

export async function getEnvironments(): Promise<string[]> {
  return request<string[]>("/api/environments", { method: "GET" });
}
