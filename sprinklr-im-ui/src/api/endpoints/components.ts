import { request } from "../client";

export async function getComponents(): Promise<string[]> {
  return request<string[]>("/api/components", { method: "GET" });
}
