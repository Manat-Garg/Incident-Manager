/**
 * --------------------------------------------------------------------------
 * Token Manager — Shared In-Memory Access Token Source
 * --------------------------------------------------------------------------
 * This module is the SINGLE SOURCE OF TRUTH for the application-managed
 * access token. All consumers must read from here; no duplicate caches
 * or localStorage fallbacks are permitted.
 *
 * SECURITY
 * --------
 * The token lives only in memory. It is lost on full page reload, which
 * is acceptable because MSAL re-acquires it silently from its own cache.
 */

let accessToken: string | null = null;
let userDisplayName: string | null = null;

export function setAccessToken(token: string | null): void {
  accessToken = token;
}

export function getAccessToken(): string | null {
  return accessToken;
}

export function clearAccessToken(): void {
  accessToken = null;
}

export function setUserDisplayName(name: string | null): void {
  userDisplayName = name;
}

export function getUserDisplayName(): string | null {
  return userDisplayName;
}
