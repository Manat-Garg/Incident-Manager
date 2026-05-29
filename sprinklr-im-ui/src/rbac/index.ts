/**
 * --------------------------------------------------------------------------
 * RBAC Public API
 * --------------------------------------------------------------------------
 * Import everything related to authorization from this module.
 *
 *   import { AuthSessionProvider, useCan, INCIDENT_CREATE } from "@/rbac";
 *
 * RULES OF THUMB
 * --------------
 * 1. NEVER check roles, groups, or object IDs in UI code.
 * 2. ALWAYS use the permission constants exported from rbac/permissions.
 * 3. ALWAYS gate UX with useCan / useCanAny / useCanAll.
 * 4. NEVER store permissions in localStorage or cookies.
 * 5. ALWAYS let the backend reject unauthorized API calls (defense in depth).
 */

// Types
export type { AuthSession, AuthUser, Permission } from "./types";

// Permission constants registry
export * from "./permissions";

// Evaluators (pure functions; usable outside React)
export { can, canAny, canAll } from "./evaluators";

// React hooks
export { useCan, useCanAny, useCanAll } from "./hooks";

// Provider
export { AuthSessionProvider } from "./provider";

// Low-level context hook (exposed for advanced use cases)
export { useAuthSessionContext } from "./store";

// Guard components
export { PermissionRouteGuard } from "./components";
