/**
 * --------------------------------------------------------------------------
 * Auth Session Store (React Context)
 * --------------------------------------------------------------------------
 * We use React Context rather than a third-party state library because:
 *   - The auth session is read-mostly after initial load.
 *   - Context provides sufficient performance for the current app scale.
 *   - It avoids adding dependencies and keeps the bundle small.
 *
 * If the application grows to hundreds of components that read permissions
 * independently, we can swap this for Zustand / Redux without changing the
 * public hooks or evaluators.
 */

import React, { createContext, useContext } from "react";
import type { AuthSession } from "./types";

/**
 * The internal shape of the auth session context.
 */
interface AuthSessionContextValue {
  /** The current session, or null if not yet loaded / unauthenticated. */
  session: AuthSession | null;

  /** True while the initial session fetch is in flight. */
  isLoading: boolean;

  /** True once the initial session fetch has completed (success or error). */
  isInitialized: boolean;

  /** True when a valid session is present (user is authenticated). */
  isAuthenticated: boolean;

  /** Error from the last session fetch attempt, if any. */
  error: Error | null;

  /**
   * Manually trigger a session refresh.
   * Called automatically on mount; exposed for explicit re-auth scenarios.
   * This sets isLoading = true and is suitable for initial load or explicit
   * user actions (e.g., a "Refresh" button).
   */
  refresh: () => Promise<void>;

  /**
   * Silently rehydrate the session from the backend without affecting
   * isLoading. Used by background refresh (periodic, tab-focus, token
   * refresh) so the UI does not flicker.
   */
  rehydrate: () => Promise<void>;
}

/**
 * Internal context object. Consumers should use the exported hooks instead.
 */
export const AuthSessionContext = createContext<AuthSessionContextValue>({
  session: null,
  isLoading: true,
  isInitialized: false,
  isAuthenticated: false,
  error: null,
  refresh: async () => {},
  rehydrate: async () => {},
});

/**
 * Low-level hook to access the raw auth session context.
 * Prefer useAuth(), usePermissions(), useCan(), etc. for common use cases.
 */
export function useAuthSessionContext(): AuthSessionContextValue {
  const ctx = useContext(AuthSessionContext);
  if (!ctx) {
    throw new Error(
      "useAuthSessionContext must be used within an AuthSessionProvider"
    );
  }
  return ctx;
}
