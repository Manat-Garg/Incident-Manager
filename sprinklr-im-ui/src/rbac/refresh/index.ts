/**
 * --------------------------------------------------------------------------
 * Session Refresh Utilities
 * --------------------------------------------------------------------------
 * Pure helpers for the auth session refresh / rehydration layer.
 * These functions are intentionally decoupled from React so they can be
 * unit-tested in isolation.
 *
 * RESPONSIBILITY SPLIT
 * --------------------
 * - sessionChanged      : compare two AuthSession snapshots to decide
 *                         whether the UI needs to re-render.
 * - REFRESH_INTERVAL_MS : how often to silently poll /api/me.
 * - REHYDRATE_DEBOUNCE_MS : minimum gap between focus/visibility-driven
 *                           revalidations to avoid refresh storms.
 */

import type { AuthSession } from "../types";

/** How often to silently re-fetch /api/me in the background (5 minutes). */
export const REFRESH_INTERVAL_MS = 5 * 60 * 1000;

/** Minimum time between tab-focus revalidations (30 seconds). */
export const REHYDRATE_DEBOUNCE_MS = 30 * 1000;

/**
 * Compare two AuthSession objects shallowly.
 * Returns true if user identity or permissions differ.
 * This prevents unnecessary React re-renders when a background refresh
 * returns exactly the same data.
 */
export function sessionChanged(
  prev: AuthSession | null,
  next: AuthSession
): boolean {
  if (!prev) return true;
  if (prev.user.id !== next.user.id) return true;
  if (prev.user.email !== next.user.email) return true;
  if (prev.permissions.length !== next.permissions.length) return true;
  return prev.permissions.some((p, i) => p !== next.permissions[i]);
}

/**
 * Custom event name dispatched by the MSAL token layer when a new
 * access token is acquired silently. The RBAC layer listens for this
 * event and immediately re-fetches /api/me so that permissions stay
 * in sync with the refreshed token.
 */
export const TOKEN_REFRESHED_EVENT = "im:tokenRefreshed";

/**
 * Dispatch a token-refreshed event from the MSAL layer.
 * Safe to call even when no listener is mounted.
 */
export function dispatchTokenRefreshed(): void {
  window.dispatchEvent(new CustomEvent(TOKEN_REFRESHED_EVENT));
}

/**
 * Re-export token state and refresh policy modules.
 * These are co-located here for discoverability.
 */
export {
  recordTokenRefresh,
  getTokenState,
  clearTokenState,
  isTokenStale,
  isTokenNearExpiry,
} from "./tokenState";

export type { TokenState } from "./tokenState";

export {
  determineRefreshStrategy,
  TOKEN_STALE_THRESHOLD_MS,
  NEAR_EXPIRY_THRESHOLD_MS,
  FOCUS_FORCE_REFRESH_COOLDOWN_MS,
} from "./refreshPolicy";

export type { RefreshTrigger, RefreshStrategy } from "./refreshPolicy";
