/**
 * --------------------------------------------------------------------------
 * Token State — Freshness Tracking
 * --------------------------------------------------------------------------
 * Tracks metadata about the current access token in a module-level variable.
 * This is NOT React state; it is plain JS state that lives outside the
 * component tree so that the refresh policy can read it synchronously
 * without triggering re-renders.
 *
 * WHY NOT localStorage?
 * ---------------------
 * Token freshness is not user-editable data. It is derived from the token
 * itself. Persisting it to localStorage would allow tampering and adds no
 * value — on app reload the token is re-acquired anyway.
 *
 * UPDATED BY
 * ----------
 * - useAccessToken.ts      : when MSAL acquires a token (initial or silent)
 * - provider.tsx           : when the provider forces a token refresh
 */

export interface TokenState {
  /** Timestamp (ms) of the last successful MSAL token acquisition. */
  lastRefreshAt: number;

  /** Token expiry timestamp (ms), or null if unavailable. */
  expiresAt: number | null;
}

let currentTokenState: TokenState | null = null;

/**
 * Record a successful token acquisition.
 * Called after MSAL returns a fresh access token.
 */
export function recordTokenRefresh(expiresAt?: number): void {
  currentTokenState = {
    lastRefreshAt: Date.now(),
    expiresAt: expiresAt ?? null,
  };
}

/**
 * Read the current token state.
 * Returns null if no token has been acquired this session.
 */
export function getTokenState(): TokenState | null {
  return currentTokenState;
}

/**
 * Clear token state. Called on logout or auth reset.
 */
export function clearTokenState(): void {
  currentTokenState = null;
}

/**
 * Check whether the token is older than the given stale threshold.
 */
export function isTokenStale(thresholdMs: number, now: number = Date.now()): boolean {
  if (!currentTokenState) return true;
  return now - currentTokenState.lastRefreshAt > thresholdMs;
}

/**
 * Check whether the token expires within the given threshold.
 */
export function isTokenNearExpiry(thresholdMs: number, now: number = Date.now()): boolean {
  if (!currentTokenState?.expiresAt) return true;
  return currentTokenState.expiresAt - now < thresholdMs;
}
