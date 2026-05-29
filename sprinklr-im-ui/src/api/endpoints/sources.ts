import { request } from "../client";

export async function getSources(): Promise<string[]> {
  return request<string[]>("/api/sources", { method: "GET" });
}
