import { request } from "../client";

export async function getSolutions(): Promise<string[]> {
  return request<string[]>("/api/solutions", { method: "GET" });
}
