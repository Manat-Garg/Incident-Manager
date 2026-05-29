import { request } from "../client";

export async function getRegions(): Promise<string[]> {
  return request<string[]>("/api/regions", { method: "GET" });
}
