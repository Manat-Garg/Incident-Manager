/**
 * --------------------------------------------------------------------------
 * Incident Permission Constants
 * --------------------------------------------------------------------------
 * These constants represent the EXACT permission strings the backend returns.
 *
 * BACKEND GROUP MAPPING (source of truth)
 * ---------------------------------------
 *   GroupAdmins:     "*"
 *   GroupIMs:        "incident.create", "incident.update", "incident.list",
 *                    "incident.transition", "incident.close"
 *   GroupViewers:    "incident.list", "incident.read"
 *   GroupStakeholders: "incident.read"
 *
 * The frontend MUST NOT invent permissions that the backend does not emit.
 * All permission checks consume the array returned by GET /api/auth/session.
 */

/** Grants the ability to create a new incident. */
export const INCIDENT_CREATE = "incident.create" as const;

/** Grants the ability to update incident metadata (title, description, severity, etc.).
 *  In the current backend model this also covers participant management, timeline
 *  edits, and RCA approval because those are all "update" operations on an incident. */
export const INCIDENT_UPDATE = "incident.update" as const;

/** Grants the ability to view / list incidents. */
export const INCIDENT_LIST = "incident.list" as const;

/** Grants the ability to transition an incident between workflow states. */
export const INCIDENT_TRANSITION = "incident.transition" as const;

/** Grants the ability to close / resolve an incident. */
export const INCIDENT_CLOSE = "incident.close" as const;

/** Grants read-only access to incident details (used by viewers and stakeholders). */
export const INCIDENT_READ = "incident.read" as const;
