/**
 * --------------------------------------------------------------------------
 * Bridge Permission Constants
 * --------------------------------------------------------------------------
 * NOTE: Bridge feature is NOT IMPLEMENTED. This file is placeholder
 * and should be IGNORED during review until the bridge workflow is wired end-to-end.
 *
 * These constants represent the EXACT permission strings the backend returns.
 *
 * BACKEND GROUP MAPPING (source of truth)
 * ---------------------------------------
 *   GroupAdmins:     "*"
 *   GroupIMs:        "bridge.manage"
 */

/** Grants the ability to create, update, or tear down a bridge for an incident. */
export const BRIDGE_MANAGE = "bridge.manage" as const;
