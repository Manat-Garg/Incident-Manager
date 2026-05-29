/**
 * --------------------------------------------------------------------------
 * PermissionGuard Component
 * --------------------------------------------------------------------------
 * A declarative component wrapper for permission-gated UI.
 *
 * Use this when you want to conditionally render a subtree based on a single
 * permission, any of a set, or all of a set.
 *
 * Why a component guard instead of just hooks?
 * - It keeps JSX clean and self-documenting.
 * - It centralizes the "fallback" pattern (e.g., hide, disable, or show a
 *   placeholder).
 * - It composes naturally with design-system components.
 *
 * Example:
 *   <PermissionGuard requires={INCIDENT_CREATE}>
 *     <CreateIncidentButton />
 *   </PermissionGuard>
 *
 *   <PermissionGuard requiresAny={[INCIDENT_UPDATE, INCIDENT_TRANSITION]}>
 *     <EditControls />
 *   </PermissionGuard>
 */

import React from "react";
import { useCan, useCanAny, useCanAll } from "../hooks";
import type { Permission } from "../types";

interface PermissionGuardProps {
  children: React.ReactNode;

  /** A single required permission. */
  requires?: Permission;

  /** At least one of these permissions must be present. */
  requiresAny?: Permission[];

  /** All of these permissions must be present. */
  requiresAll?: Permission[];

  /**
   * Optional fallback rendered when the permission check fails.
   * Defaults to rendering nothing (null).
   */
  fallback?: React.ReactNode;
}

export const PermissionGuard: React.FC<PermissionGuardProps> = ({
  children,
  requires,
  requiresAny,
  requiresAll,
  fallback = null,
}) => {
  const hasSingle = useCan(requires ?? ("" as Permission));
  const hasAny = useCanAny(requiresAny ?? []);
  const hasAll = useCanAll(requiresAll ?? []);

  let allowed = false;

  if (requires !== undefined) {
    allowed = hasSingle;
  } else if (requiresAny !== undefined && requiresAny.length > 0) {
    allowed = hasAny;
  } else if (requiresAll !== undefined && requiresAll.length > 0) {
    allowed = hasAll;
  } else {
    // No requirements specified; default to allowed to match EditableGate.
    // When no permission constraint is declared, the content should render.
    allowed = true;
  }

  return <>{allowed ? children : fallback}</>;
};
