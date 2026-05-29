/**
 * --------------------------------------------------------------------------
 * Auth Session API
 * --------------------------------------------------------------------------
 * This module defines the contract between the frontend and the backend for
 * retrieving the current user's authorization snapshot.
 *
 * BACKEND CONTRACT
 * ----------------
 * Endpoint: GET /api/me
 * Response:  AuthSession
 *
 * The backend MUST:
 *   - Validate the Bearer token (MSAL / Entra).
 *   - Resolve the token to a user identity.
 *   - Look up the permissions granted to that user.
 *   - Return them in a stable JSON shape.
 *
 * The backend MUST NOT:
 *   - Return role names or group IDs (those are backend implementation details).
 *   - Expect the frontend to perform any authorization logic beyond checking
 *     the permission strings it receives.
 *
 * FRONTEND RESPONSIBILITIES
 * -------------------------
 * - Call this endpoint once during app bootstrap (after auth token is ready).
 * - Cache the result centrally (AuthSessionProvider / React Context).
 * - Re-fetch only when the session is stale or the user explicitly refreshes.
 * - NEVER persist permissions to localStorage; they must be re-validated on
 *   every app bootstrap to prevent tampering.
 */

import { request } from "../client";
import type { AuthSession } from "../../rbac/types";

/**
 * Fetches the current user's auth session from the backend.
 *
 * @returns Promise<AuthSession>
 * @throws If the request fails (network error, 401, 403, etc.)
 */
export async function fetchAuthSession(): Promise<AuthSession> {
  return request<AuthSession>("/api/me", { method: "GET" });
}
