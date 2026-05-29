/**
 * --------------------------------------------------------------------------
 * PermissionRouteGuard Component
 * --------------------------------------------------------------------------
 * A layout-route guard that prevents child routes from rendering until the
 * user's authorization state is known and valid.
 *
 * PRE-RENDER PROTECTION EXPLAINED
 * -------------------------------
 * React Router v6 evaluates a layout route's `element` before deciding
 * whether to render its children. When this guard renders <Outlet>, the
 * child route element is instantiated. When it renders a loading spinner,
 * a 403 page, or <Navigate>, the child is NEVER created. This is true
 * pre-render protection: the protected page component does not mount,
 * its hooks do not run, and its side effects do not fire.
 *
 * WHY FRONTEND ROUTES ARE NOT SECURITY BOUNDARIES
 * -----------------------------------------------
 * Browser-side JavaScript can be disabled, tampered with, or bypassed
 * entirely. A user with a valid Bearer token can always craft raw HTTP
 * requests to backend endpoints. Therefore:
 *   - The backend MUST validate authorization on every API request.
 *   - These route guards are purely UX affordances.
 *   - They reduce confusion and accidental data entry, but do not prevent
 *     a motivated attacker from accessing backend resources.
 *
 * AUTHENTICATED vs AUTHORIZED vs UNAUTHENTICATED
 * ----------------------------------------------
 *   - Loading      : session fetch is in flight → render loadingElement.
 *   - Unauthenticated: no valid session → redirect or render unauthenticatedElement.
 *   - Unauthorized : session exists but lacks required permission(s) → render 403.
 *   - Authorized   : session exists and permissions match → render <Outlet>.
 */

import React from "react";
import { Outlet, Navigate } from "react-router-dom";
import { useAuthSessionContext } from "../store";
import { can, canAny, canAll } from "../evaluators";
import type { Permission } from "../types";

interface PermissionRouteGuardProps {
  /** A single required permission to access the route. */
  requires?: Permission;

  /** At least one of these permissions must be present. */
  requiresAny?: Permission[];

  /** All of these permissions must be present. */
  requiresAll?: Permission[];

  /** Where to redirect an unauthenticated user. Defaults to "/". */
  redirectTo?: string;

  /** Rendered while the auth session is still loading. */
  loadingElement?: React.ReactNode;

  /** Rendered when the user is authenticated but lacks permission(s). */
  unauthorizedElement?: React.ReactNode;

  /** Rendered when there is no authenticated session. */
  unauthenticatedElement?: React.ReactNode;
}

export const PermissionRouteGuard: React.FC<PermissionRouteGuardProps> = ({
  requires,
  requiresAny,
  requiresAll,
  redirectTo = "/",
  loadingElement = null,
  unauthorizedElement,
  unauthenticatedElement,
}) => {
  const { session, isLoading } = useAuthSessionContext();

  /**
   * While permissions are unknown we block the entire route subtree.
   * This is the critical line that prevents flicker: the child route
   * element is not rendered until we have a definitive yes/no.
   */
  if (isLoading) {
    return <>{loadingElement}</>;
  }

  /**
   * No session means the user is unauthenticated (or the session fetch
   * failed). We either render a dedicated unauthenticated UI or redirect
   * to a safe fallback route.
   */
  if (!session) {
    if (unauthenticatedElement) {
      return <>{unauthenticatedElement}</>;
    }
    return <Navigate to={redirectTo} replace />;
  }

  const permissions = session.permissions;
  let allowed = false;

  if (requires !== undefined) {
    allowed = can(permissions, requires);
  } else if (requiresAny !== undefined && requiresAny.length > 0) {
    allowed = canAny(permissions, requiresAny);
  } else if (requiresAll !== undefined && requiresAll.length > 0) {
    allowed = canAll(permissions, requiresAll);
  } else {
    // No explicit requirements on this guard — authenticated users pass.
    allowed = true;
  }

  if (!allowed) {
    if (unauthorizedElement) {
      return <>{unauthorizedElement}</>;
    }
    return <Navigate to="/unauthorized" replace />;
  }

  /**
   * Permission check passed. Render the child route via <Outlet>.
   * The child component mounts for the first time here, guaranteeing
   * no flash of unauthorized content occurred earlier.
   */
  return <Outlet />;
};
