/**
 * --------------------------------------------------------------------------
 * Refresh Policy — Smart Token Refresh Strategy
 * --------------------------------------------------------------------------
 * Decides whether a refresh cycle should perform a lightweight session
 * rehydration (fetch /api/me with existing token) or an expensive identity
 * refresh (force a new token from Entra, then rehydrate).
 *
 * ARCHITECTURE PRINCIPLE
 * ----------------------
 * There are two distinct operations:
 *   1. Session Rehydration — cheap, just calls GET /api/me.
 *   2. Identity Refresh    — expensive, forces MSAL to bypass cache and
 *                            request a fresh token from Entra.
 *
 * The policy decides which operation to use based on:
 *   - What triggered the refresh (periodic, focus, token-event, bootstrap)
 *   - How old the current token is
 *   - How close the token is to expiry
 *
 * This keeps Entra load low while ensuring RBAC permissions stay accurate
 * at important lifecycle boundaries.
 */

import { getTokenState, isTokenStale, isTokenNearExpiry } from "./tokenState";

/** How old a token must be before focus/bootstrap triggers a force refresh (15 min). */
export const TOKEN_STALE_THRESHOLD_MS = 15 * 60 * 1000;

/** How close to expiry a token must be to trigger a force refresh (10 min). */
export const NEAR_EXPIRY_THRESHOLD_MS = 10 * 60 * 1000;

/** Minimum time between focus-driven force refreshes (5 min). */
export const FOCUS_FORCE_REFRESH_COOLDOWN_MS = 5 * 60 * 1000;

export type RefreshTrigger =
  | "bootstrap"
  | "periodic"
  | "focus"
  | "visibility"
  | "token-event";

export type RefreshStrategy = "rehydrate" | "force-refresh";

/**
 * Determine the appropriate refresh strategy for the given context.
 *
 * Rules:
 *   - No token state recorded                → force-refresh
 *   - Token near expiry                      → force-refresh
 *   - Periodic refresh                       → rehydrate (cheap keep-alive)
 *   - Token-event (MSAL already refreshed)   → rehydrate
 *   - Focus / visibility with stale token    → force-refresh
 *   - Bootstrap with stale token             → force-refresh
 *   - Otherwise                              → rehydrate
 */
export function determineRefreshStrategy(
  trigger: RefreshTrigger,
  now: number = Date.now()
): RefreshStrategy {
  const tokenState = getTokenState();

  // No token state = first load or cleared → force refresh to establish baseline
  if (!tokenState) {
    return "force-refresh";
  }

  // Token explicitly near expiry → always force refresh regardless of trigger
  if (isTokenNearExpiry(NEAR_EXPIRY_THRESHOLD_MS, now)) {
    return "force-refresh";
  }

  // Periodic and token-event refreshes are cheap keep-alive; never force
  if (trigger === "periodic" || trigger === "token-event") {
    return "rehydrate";
  }

  // Focus / visibility: force refresh only if token is stale enough
  if (
    (trigger === "focus" || trigger === "visibility") &&
    isTokenStale(TOKEN_STALE_THRESHOLD_MS, now)
  ) {
    return "force-refresh";
  }

  // Bootstrap: force refresh only if token is stale enough
  if (trigger === "bootstrap" && isTokenStale(TOKEN_STALE_THRESHOLD_MS, now)) {
    return "force-refresh";
  }

  // Default: lightweight rehydrate
  return "rehydrate";
}
