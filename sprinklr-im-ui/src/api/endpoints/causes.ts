import { request } from "../client";

export async function getCauses(): Promise<string[]> {
  return request<string[]>("/api/causes", { method: "GET" });
}
