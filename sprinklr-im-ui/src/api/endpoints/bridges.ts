// NOTE: Bridge feature is NOT IMPLEMENTED. This API layer is placeholder
// and should be IGNORED during review until the bridge workflow is wired end-to-end.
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
