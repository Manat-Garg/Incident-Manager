/**
 * --------------------------------------------------------------------------
 * RBAC Core Types
 * --------------------------------------------------------------------------
 * Frontend RBAC operates exclusively on permission strings delivered by the
 * backend GET /api/me endpoint. No role names, Entra group IDs, or hardcoded
 * identities should ever be checked in the UI. The backend is the single
 * source of truth for authorization decisions.
 *
 * BACKEND RESPONSE SHAPE
 * ----------------------
 * {
 *   "user": {
 *     "id": "...",
 *     "email": "..."
 *   },
 *   "permissions": [
 *     "incident.create",
 *     "incident.update",
 *     "incident.list"
 *   ]
 * }
 *
 * Permission strings follow a dot-namespaced convention:
 *   <resource>.<action>
 */

/**
 * A Permission is a branded string type. This provides nominal typing so that
 * permission constants cannot be accidentally interchanged with arbitrary
 * strings, improving safety at call-sites.
 */
export type Permission = string & { __brand?: "Permission" };

/**
 * Minimal user information returned by the backend /api/me endpoint.
 * The frontend should NOT infer permissions from user metadata; it must
 * always rely on the explicit permissions array.
 */
export interface AuthUser {
  /** Unique identifier for the user (e.g., Entra OID or internal ID). */
  id: string;

  /** Email address of the authenticated user. */
  email: string;
}

/**
 * AuthSession represents the authoritative authorization snapshot for the
 * currently authenticated user. It is fetched from GET /api/me and cached
 * centrally so that every permission check is consistent and fast.
 *
 * Why centralize?
 * - Prevents drift between components that might otherwise fetch their own
 *   permission data.
 * - Provides a single refresh point when permissions change.
 * - Makes testing and mocking straightforward.
 */
export interface AuthSession {
  /** Authenticated user info (display-only; never used for access decisions). */
  user: AuthUser;

  /**
   * Array of permission strings granted to the user.
   * The wildcard "*" grants all permissions.
   */
  permissions: Permission[];
}
