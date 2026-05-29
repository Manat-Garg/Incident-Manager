import { request } from "../client";

export async function getServices(): Promise<string[]> {
  return request<string[]>("/api/services", { method: "GET" });
}
