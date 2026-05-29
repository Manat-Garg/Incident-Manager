/**
 * --------------------------------------------------------------------------
 * Bridge Permission Constants
 * --------------------------------------------------------------------------
 * These constants represent the EXACT permission strings the backend returns.
 *
 * BACKEND GROUP MAPPING (source of truth)
 * ---------------------------------------
 *   GroupAdmins:     "*"
 *   GroupIMs:        "bridge.manage"
 */

/** Grants the ability to create, update, or tear down a bridge for an incident. */
export const BRIDGE_MANAGE = "bridge.manage" as const;
