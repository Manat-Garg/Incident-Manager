/**
 * --------------------------------------------------------------------------
 * Incident Service — Barrel Re-export
 * --------------------------------------------------------------------------
 * This file no longer contains request logic. It re-exports domain operations
 * from the canonical api/endpoints layer so that existing consumers continue
 * to work without import changes.
 *
 * All HTTP requests flow through api/client.ts.
 * All token management flows through auth/tokenManager.ts.
 */

export { setAccessToken } from "../auth/tokenManager";

export type { CustomerIncidentHistoryQuery } from "../types/customer";
export type { ActionItemInput, ActionItem } from "../types/actionItem";

export { toCreateIncidentRequest } from "../api/adapters/incidents";

export {
  getWorkflowStates,
  getWorkflowTransitions,
  getWorkflowTimingKeys,
} from "../api/endpoints/workflows";

export {
  createIncidentFromContract,
  createIncident,
  getIncidents,
  getIncidentById,
  updateIncident,
} from "../api/endpoints/incidents";

export {
  addParticipants,
  listParticipants,
  assignRoleToParticipant,
} from "../api/endpoints/participants";

export {
  addTimelineEntry,
  getTimeline,
} from "../api/endpoints/timeline";

export {
  getStateTimings,
  upsertStateTiming,
} from "../api/endpoints/timings";

export {
  getRCA,
  updateRCA,
  updateOrApproveRCA,
  approveRCA,
} from "../api/endpoints/rca";

export {
  createActionItems,
  listActionItems,
  updateActionItem,
} from "../api/endpoints/actionItems";

export {
  getCustomerIncidentHistory,
} from "../api/endpoints/customers";
