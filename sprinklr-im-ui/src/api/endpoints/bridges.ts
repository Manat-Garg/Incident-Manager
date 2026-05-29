import { request } from "../client";
import { BridgeInput } from "../../types/bridge";

export interface BridgeOption {
  id: string;
  name: string;
}

export async function getBridges(): Promise<BridgeOption[]> {
  return request<BridgeOption[]>("/api/bridges", { method: "GET" });
}

export async function createBridge(
  incidentId: string,
  input: BridgeInput
): Promise<void> {
  return request<void>(`/api/incidents/${incidentId}/bridges`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}
