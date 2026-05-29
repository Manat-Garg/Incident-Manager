/**
 * --------------------------------------------------------------------------
 * Permission Evaluators
 * --------------------------------------------------------------------------
 * These pure functions perform permission checks against a permissions array.
 * They are intentionally decoupled from React so they can be used in:
 *   - React hooks
 *   - Route guards
 *   - Utility logic
 *   - Unit tests
 *
 * DESIGN DECISIONS
 * ----------------
 * 1. Backend is the source of truth
 *    The frontend NEVER decides who can do what. It only evaluates the
 *    permission list returned by the backend session endpoint. This prevents
 *    authorization logic from being split across frontend and backend, which
 *    inevitably leads to security holes.
 *
 * 2. Wildcard support
 *    A permission string "*" grants everything. This is useful for super-user
 *    or bootstrap scenarios without requiring the backend to enumerate every
 *    individual permission.
 *
 * 3. Null-safety
 *    All evaluators accept undefined / null permission arrays. In that case
 *    they return false (except can with "*" if explicitly present, which is
 *    impossible when the array is missing). This prevents runtime crashes when
 *    the session is still loading or the user is unauthenticated.
 *
 * 4. No role/group checks
 *    These functions accept ONLY permission strings. Role names, Entra group
 *    IDs, or any other identity metadata are intentionally absent from the
 *    signature. If the business needs to change how roles map to permissions,
 *    that change happens entirely on the backend.
 */

import type { Permission } from "./types";

/**
 * Checks whether the given permissions array includes the requested permission.
 * Returns true if the wildcard "*" is present.
 *
 * @param permissions - The user's permission list (may be undefined / null).
 * @param permission  - The permission to test.
 * @returns boolean
 */
export function can(
  permissions: Permission[] | undefined | null,
  permission: Permission
): boolean {
  if (!Array.isArray(permissions)) {
    return false;
  }
  // Wildcard grants everything.
  if (permissions.includes("*" as Permission)) {
    return true;
  }
  return permissions.includes(permission);
}

/**
 * Checks whether the user has ANY of the listed permissions.
 * Useful for UI gating where multiple paths lead to the same action.
 *
 * @param permissions        - The user's permission list.
 * @param requiredPermissions - At least one of these must be present.
 * @returns boolean
 */
export function canAny(
  permissions: Permission[] | undefined | null,
  requiredPermissions: Permission[]
): boolean {
  if (!Array.isArray(permissions) || requiredPermissions.length === 0) {
    return false;
  }
  if (permissions.includes("*" as Permission)) {
    return true;
  }
  return requiredPermissions.some((p) => permissions.includes(p));
}

/**
 * Checks whether the user has ALL of the listed permissions.
 * Useful for composite actions that require multiple distinct grants.
 *
 * @param permissions        - The user's permission list.
 * @param requiredPermissions - Every one of these must be present.
 * @returns boolean
 */
export function canAll(
  permissions: Permission[] | undefined | null,
  requiredPermissions: Permission[]
): boolean {
  if (!Array.isArray(permissions) || requiredPermissions.length === 0) {
    return false;
  }
  if (permissions.includes("*" as Permission)) {
    return true;
  }
  return requiredPermissions.every((p) => permissions.includes(p));
}
