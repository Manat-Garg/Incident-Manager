/**
 * --------------------------------------------------------------------------
 * Auth Session Provider
 * --------------------------------------------------------------------------
 * This component fetches the user's authorization snapshot from the backend
 * via GET /api/me and makes it available to the entire React tree via
 * AuthSessionContext.
 *
 * HYDRATION FLOW
 * --------------
 *   App load → evaluate refresh policy → fetch /api/me → store session → render
 *
 * SMART REFRESH STRATEGY
 * ----------------------
 * The provider distinguishes between two refresh operations:
 *
 *   1. Session Rehydration (lightweight)
 *      - Re-fetches GET /api/me with the existing token
 *      - Used for: periodic keep-alive, token-event sync, fresh-token focus
 *
 *   2. Identity Refresh (expensive)
 *      - Forces MSAL to bypass cache and request a fresh token from Entra
 *      - Then re-fetches GET /api/me
 *      - Used for: stale tokens on focus, near-expiry tokens, bootstrap
 *
 * This keeps Entra load low while ensuring RBAC stays accurate at
 * important lifecycle boundaries.
 *
 * The provider blocks permission evaluation until the initial fetch
 * completes. This prevents:
 *   - Permission flickering (content appearing then disappearing)
 *   - Unauthorized content flashes
 *   - Route flashing
 *
 * PLACEMENT
 * ---------
 * Mount this provider INSIDE your authentication gate (e.g., AuthLoader / MSAL)
 * so that the access token is already available when /api/me runs.
 *
 * SECURITY NOTES
 * --------------
 * - Permissions are NOT persisted to localStorage. They live only in memory.
 * - The backend re-validates the token on every /api/me request.
 * - The frontend is purely UX-gating; the backend remains the authority.
 */

import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useMsal } from "@azure/msal-react";
import { fetchAuthSession } from "../api/endpoints/session";
import { setAccessToken } from "../auth/tokenManager";
import { apiTokenRequest } from "../auth/authConfig";
import { AuthSessionContext } from "./store";
import type { AuthSession, AuthUser } from "./types";
import {
  sessionChanged,
  REFRESH_INTERVAL_MS,
  REHYDRATE_DEBOUNCE_MS,
  TOKEN_REFRESHED_EVENT,
  recordTokenRefresh,
  determineRefreshStrategy,
} from "./refresh";
import type { RefreshTrigger, RefreshStrategy } from "./refresh";

/**
 * Enrich the session with email from MSAL accounts when the backend
 * returns an empty email. Access tokens scoped to custom APIs do not
 * carry the email claim, so the backend /api/me may return user.email = "".
 * MSAL's AccountInfo.username contains the email from the ID token.
 */
function enrichWithEmail(
  session: AuthSession,
  accounts: readonly { username?: string }[]
): AuthSession {
  if (session.user.email) return session;
  const msalEmail = accounts[0]?.username;
  if (!msalEmail) return session;
  return {
    ...session,
    user: { ...session.user, email: msalEmail } as AuthUser,
  };
}

interface AuthSessionProviderProps {
  children: React.ReactNode;
  skipAutoFetch?: boolean;
  initialSession?: AuthSession | null;
}

export const AuthSessionProvider: React.FC<AuthSessionProviderProps> = ({
  children,
  skipAutoFetch = false,
  initialSession = null,
}) => {
  const { instance, accounts } = useMsal();

  const [session, setSession] = useState<AuthSession | null>(initialSession);
  const [isLoading, setIsLoading] = useState(!skipAutoFetch && !initialSession);
  const [isInitialized, setIsInitialized] = useState(
    Boolean(skipAutoFetch || initialSession)
  );
  const [error, setError] = useState<Error | null>(null);

  /**
   * Lock reference. Holds the promise of an in-flight refresh cycle.
   * Prevents duplicate concurrent refreshes and refresh storms.
   */
  const lockRef = useRef<Promise<void> | null>(null);

  /**
   * Timestamp of the last background rehydration. Used to debounce
   * focus/visibility-driven revalidations.
   */
  const lastRehydrateRef = useRef<number>(0);

  /**
   * Execute a locked refresh cycle. The lock ensures that even if this
   * function is called multiple times in rapid succession, only one
   * cycle runs and all callers await the same promise.
   */
  const executeLocked = useCallback(
    async (operation: () => Promise<void>): Promise<void> => {
      if (lockRef.current) {
        await lockRef.current;
        return;
      }
      const promise = operation();
      lockRef.current = promise;
      try {
        await promise;
      } finally {
        lockRef.current = null;
      }
    },
    []
  );

  /**
   * Force a fresh access token from MSAL / Entra.
   * Bypasses the MSAL token cache so that group claims are current.
   * Records the token state so the refresh policy can make decisions.
   */
  const forceRefreshToken = useCallback(async (): Promise<void> => {
    if (accounts.length === 0) return;

    const resp = await instance.acquireTokenSilent({
      scopes: apiTokenRequest.scopes,
      account: accounts[0],
      forceRefresh: true,
    });

    setAccessToken(resp.accessToken);
    recordTokenRefresh(resp.expiresOn?.getTime());
  }, [instance, accounts]);

  /**
   * Run a complete refresh cycle:
   *   1. Consult the refresh policy to decide strategy.
   *   2. If force-refresh: acquire a fresh token from Entra.
   *   3. Rehydrate: fetch /api/me.
   *   4. Update centralized auth state.
   *
   * The `touchLoading` flag controls whether isLoading is set to true.
   * Background cycles (periodic, focus) should NOT touch loading state.
   * Bootstrap / explicit refreshes SHOULD touch loading state.
   */
  const runRefreshCycle = useCallback(
    async (trigger: RefreshTrigger, touchLoading: boolean): Promise<void> => {
      await executeLocked(async () => {
        if (touchLoading) {
          setIsLoading(true);
        }
        setError(null);

        let strategy: RefreshStrategy = "rehydrate";
        try {
          strategy = determineRefreshStrategy(trigger);

          if (strategy === "force-refresh") {
            await forceRefreshToken();
          }

          const data = await fetchAuthSession();
          const enriched = enrichWithEmail(data, accounts);

          setSession((prev) => {
            if (sessionChanged(prev, enriched)) {
              return enriched;
            }
            return prev;
          });
          setError(null);
        } catch (err) {
          const is401 =
            err instanceof Error &&
            (err.message.includes("401") || err.message.includes("Authentication required"));

          if (is401 && strategy !== "force-refresh") {
            // Token expired but policy chose rehydrate. Force refresh and retry once.
            try {
              await forceRefreshToken();
              const data = await fetchAuthSession();
              const enriched = enrichWithEmail(data, accounts);
              setSession((prev) => {
                if (sessionChanged(prev, enriched)) {
                  return enriched;
                }
                return prev;
              });
              setError(null);
            } catch (retryErr) {
              if (touchLoading) {
                setSession(null);
                setError(retryErr instanceof Error ? retryErr : new Error(String(retryErr)));
              }
            }
          } else {
            if (touchLoading) {
              // Bootstrap / explicit refresh: clear session on failure
              setSession(null);
              setError(err instanceof Error ? err : new Error(String(err)));
            }
            // Background refresh: preserve existing session on transient failure
          }
        } finally {
          if (touchLoading) {
            setIsLoading(false);
          }
          setIsInitialized(true);
        }
      });
    },
    [executeLocked, forceRefreshToken, accounts]
  );

  /**
   * REFRESH — initial / explicit refresh.
   * Sets isLoading = true. Consults policy; may force a fresh token.
   */
  const refresh = useCallback(async () => {
    await runRefreshCycle("bootstrap", true);
  }, [runRefreshCycle]);

  /**
   * REHYDRATE — silent background refresh.
   * Does NOT touch isLoading. Consults policy; may force a fresh token
   * if the token is stale or near expiry.
   */
  const rehydrate = useCallback(async () => {
    await runRefreshCycle("periodic", false);
  }, [runRefreshCycle]);

  /**
   * INITIAL BOOTSTRAP
   * -----------------
   * Evaluate refresh policy and fetch /api/me once on mount.
   * This is the only call that sets isLoading = true.
   */
  useEffect(() => {
    if (!skipAutoFetch && !initialSession) {
      refresh();
    }
  }, [skipAutoFetch, initialSession, refresh]);

  /**
   * BACKGROUND REFRESH LAYER
   * ------------------------
   * Activated only after the initial session has resolved.
   */
  useEffect(() => {
    if (!isInitialized) return;

    /**
     * 1. PERIODIC REFRESH
     * Lightweight rehydrate by default. The policy will only force a
     * token refresh if the token is near expiry.
     */
    const intervalId = setInterval(() => {
      runRefreshCycle("periodic", false);
    }, REFRESH_INTERVAL_MS);

    /**
     * 2. TOKEN-REFRESH SYNC
     * When MSAL silently refreshes the token, the token state is already
     * updated by useAccessToken. The policy will see a fresh token and
     * decide rehydrate (lightweight).
     */
    const handleTokenRefreshed = () => {
      runRefreshCycle("token-event", false);
    };
    window.addEventListener(TOKEN_REFRESHED_EVENT, handleTokenRefreshed);

    /**
     * 3. TAB-FOCUS / VISIBILITY REVALIDATION
     * Debounced. The policy decides force-refresh vs rehydrate based on
     * token age.
     */
    const handleVisibilityChange = () => {
      if (document.visibilityState !== "visible") return;
      const now = Date.now();
      if (now - lastRehydrateRef.current < REHYDRATE_DEBOUNCE_MS) return;
      lastRehydrateRef.current = now;
      runRefreshCycle("visibility", false);
    };
    document.addEventListener("visibilitychange", handleVisibilityChange);

    /**
     * 4. WINDOW FOCUS REVALIDATION
     */
    const handleWindowFocus = () => {
      const now = Date.now();
      if (now - lastRehydrateRef.current < REHYDRATE_DEBOUNCE_MS) return;
      lastRehydrateRef.current = now;
      runRefreshCycle("focus", false);
    };
    window.addEventListener("focus", handleWindowFocus);

    return () => {
      clearInterval(intervalId);
      window.removeEventListener(TOKEN_REFRESHED_EVENT, handleTokenRefreshed);
      document.removeEventListener("visibilitychange", handleVisibilityChange);
      window.removeEventListener("focus", handleWindowFocus);
    };
  }, [isInitialized, runRefreshCycle]);

  const isAuthenticated = session !== null;

  const value = useMemo(
    () => ({
      session,
      isLoading,
      isInitialized,
      isAuthenticated,
      error,
      refresh,
      rehydrate,
    }),
    [session, isLoading, isInitialized, isAuthenticated, error, refresh, rehydrate]
  );

  return (
    <AuthSessionContext.Provider value={value}>
      {children}
    </AuthSessionContext.Provider>
  );
};
