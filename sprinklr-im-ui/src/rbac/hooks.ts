/**
 * --------------------------------------------------------------------------
 * RBAC React Hooks
 * --------------------------------------------------------------------------
 * These hooks provide a declarative, performant way to gate UI elements
 * based on backend-driven permissions.
 *
 * HYDRATION SAFETY
 * ----------------
 * All permission hooks return "deny" values while the auth session is still
 * loading (isLoading === true). This prevents:
 *   - Unauthorized content flashing before permissions resolve
 *   - Buttons appearing then disappearing
 *   - Route guards redirecting incorrectly during bootstrap
 *
 * Once isInitialized becomes true, hooks evaluate the actual permissions
 * array from the backend. If the user is unauthenticated, all checks return
 * false.
 *
 * USAGE GUIDELINES
 * ----------------
 * - Use useAuth() when you need user info or auth state (isAuthenticated).
 * - Use useCan() for single-permission gates (buttons, menu items).
 * - Use useCanAny() when multiple permissions satisfy a gate (e.g., edit OR
 *   admin).
 * - Use useCanAll() when a feature requires several distinct grants.
 * - Use usePermissions() when you need the raw list (e.g., for debugging,
 *   logging, or building dynamic menus).
 *
 * PERFORMANCE
 * -----------
 * All hooks rely on useMemo so that permission arrays and boolean results
 * are stable across renders unless the session changes. This prevents
 * unnecessary re-renders in downstream components.
 */

import { useMemo } from "react";
import { useAuthSessionContext } from "./store";
import { can, canAny, canAll } from "./evaluators";
import type { Permission, AuthUser } from "./types";

/**
 * Returns the full auth state: user, permissions, and loading flags.
 * Use this when you need to display user info or check authentication
 * status beyond simple permission checks.
 */
export function useAuth(): {
  user: AuthUser | null;
  permissions: Permission[];
  isLoading: boolean;
  isInitialized: boolean;
  isAuthenticated: boolean;
  error: Error | null;
} {
  const { session, isLoading, isInitialized, isAuthenticated, error } =
    useAuthSessionContext();

  return useMemo(
    () => ({
      user: session?.user ?? null,
      permissions: session?.permissions ?? [],
      isLoading,
      isInitialized,
      isAuthenticated,
      error,
    }),
    [session, isLoading, isInitialized, isAuthenticated, error]
  );
}

/**
 * Returns the raw permissions array from the current auth session.
 * Returns an empty array while loading or when unauthenticated.
 */
export function usePermissions(): Permission[] {
  const { session } = useAuthSessionContext();
  return useMemo(() => session?.permissions ?? [], [session?.permissions]);
}

/**
 * Returns true if the current user has the specified permission.
 * Returns FALSE while the auth session is still loading to prevent
 * unauthorized content from flashing during bootstrap.
 *
 * @param permission - The permission to check.
 * @returns boolean
 *
 * Example:
 *   const canCreate = useCan(INCIDENT_CREATE);
 *   {canCreate && <button>Create Incident</button>}
 */
export function useCan(permission: Permission): boolean {
  const { session, isLoading } = useAuthSessionContext();
  return useMemo(() => {
    if (isLoading) return false;
    return can(session?.permissions, permission);
  }, [isLoading, session?.permissions, permission]);
}

/**
 * Returns true if the current user has ANY of the specified permissions.
 * Returns FALSE while the auth session is still loading.
 *
 * @param requiredPermissions - Array of permissions; at least one must match.
 * @returns boolean
 *
 * Example:
 *   const canEdit = useCanAny([INCIDENT_UPDATE, INCIDENT_TRANSITION]);
 */
export function useCanAny(requiredPermissions: Permission[]): boolean {
  const { session, isLoading } = useAuthSessionContext();
  return useMemo(() => {
    if (isLoading) return false;
    return canAny(session?.permissions, requiredPermissions);
  }, [isLoading, session?.permissions, requiredPermissions]);
}

/**
 * Returns true if the current user has ALL of the specified permissions.
 * Returns FALSE while the auth session is still loading.
 *
 * @param requiredPermissions - Array of permissions; every one must match.
 * @returns boolean
 *
 * Example:
 *   const canPublish = useCanAll([INCIDENT_UPDATE, INCIDENT_TRANSITION]);
 */
export function useCanAll(requiredPermissions: Permission[]): boolean {
  const { session, isLoading } = useAuthSessionContext();
  return useMemo(() => {
    if (isLoading) return false;
    return canAll(session?.permissions, requiredPermissions);
  }, [isLoading, session?.permissions, requiredPermissions]);
}
