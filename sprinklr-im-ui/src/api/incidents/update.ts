import { Incident } from "../../types/incident";
import { updateIncident as patchIncident } from "../endpoints/incidents";
import { transitionIncident } from "../endpoints/incidents";
import { upsertStateTiming } from "../endpoints/timings";
import {
  UpdateIncidentStatusPayload,
  UpdateIncidentLifecyclePayload,
  IncidentUpdateResult,
} from "./types";

/**
 * Transition an incident to a new workflow state.
 * The backend owns workflow validation, timing key application,
 * timeline entry creation, and audit logging.
 *
 * Frontend sends only the target state; backend is source of truth.
 */
export async function updateIncidentStatus(
  incidentId: string,
  payload: UpdateIncidentStatusPayload
): Promise<IncidentUpdateResult<Incident>> {
  const state = payload?.state;
  const note = payload?.note;

  try {
    const incident = await transitionIncident(incidentId, { to: state, note });
    return { success: true, incident };
  } catch (error) {
    return { success: false, error: error instanceof Error ? error : new Error(String(error)) };
  }
}

/**
 * Record a lifecycle timing event for an incident.
 * Uses dedicated POST /api/incidents/:id/state-timings endpoint (upsert).
 */
export async function updateIncidentLifecycle(
  incidentId: string,
  payload: UpdateIncidentLifecyclePayload
): Promise<IncidentUpdateResult<void>> {
  try {
    await upsertStateTiming(incidentId, {
      state: payload.key,
      entered_at: payload.recordedAt,
    });
    return { success: true };
  } catch (error) {
    return { success: false, error: error instanceof Error ? error : new Error(String(error)) };
  }
}

/**
 * Generic incident update — PATCH /api/incidents/:id with any partial payload.
 * The backend accepts partial payloads and returns the fully updated incident object.
 */
export async function updateIncident(
  incidentId: string,
  patch: Record<string, unknown>
): Promise<IncidentUpdateResult<Incident>> {
  try {
    const incident = await patchIncident(incidentId, patch);
    return { success: true, incident };
  } catch (error) {
    return { success: false, error: error instanceof Error ? error : new Error(String(error)) };
  }
}
