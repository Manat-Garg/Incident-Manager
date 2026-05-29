/**
 * --------------------------------------------------------------------------
 * EditableGate
 * --------------------------------------------------------------------------
 * A layout wrapper that toggles between an editable (interactive) view and a
 * read-only (static) view based on backend permissions.
 *
 * WHY THIS EXISTS
 * ---------------
 * Incident pages must support viewers who can read but not modify. Rather
 * than scattering `if (canEdit)` checks inside every field, form, and button,
 * EditableGate accepts both views as children and renders the correct one
 * based on a single permission check.
 *
 * This keeps components clean: the editable child assumes it always has
 * permission, and the read-only child assumes it never needs to handle
 * interaction. The gate decides which assumption is true.
 *
 * USAGE PATTERNS
 * --------------
 * 1. Pass a permission prop and let the gate decide:
 *    <EditableGate requires={INCIDENT_UPDATE}>
 *      <EditableForm />
 *      <ReadOnlyView />
 *    </EditableGate>
 *
 * 2. Pass an explicit `editable` boolean for server-driven modes:
 *    <EditableGate editable={serverSaysCanEdit}>
 *      <EditableForm />
 *      <ReadOnlyView />
 *    </EditableGate>
 *
 * SCALABILITY
 * -----------
 * - Future server-driven allowed-actions can be fed into the `editable`
 *   boolean prop without changing child components.
 * - Tenant-aware capabilities can be evaluated in the parent and passed as
 *   `editable`.
 */

import React, { useMemo } from "react";
import { useCan, useCanAny, useCanAll } from "../hooks";
import type { Permission } from "../types";

interface EditableGateProps {
  children: React.ReactNode;
  readOnly: React.ReactNode;

  /**
   * Optional: explicitly control editability. When provided, this takes
   * precedence over permission-based evaluation.
   */
  editable?: boolean;

  /** Permission required to show the editable view. */
  requires?: Permission;

  /** At least one of these permissions must be present. */
  requiresAny?: Permission[];

  /** All of these permissions must be present. */
  requiresAll?: Permission[];
}

export const EditableGate: React.FC<EditableGateProps> = ({
  children,
  readOnly,
  editable: editableProp,
  requires,
  requiresAny,
  requiresAll,
}) => {
  const hasSingle = useCan(requires ?? ("" as Permission));
  const hasAny = useCanAny(requiresAny ?? []);
  const hasAll = useCanAll(requiresAll ?? []);

  const permissionEditable = useMemo(() => {
    if (requires !== undefined) return hasSingle;
    if (requiresAny !== undefined && requiresAny.length > 0) return hasAny;
    if (requiresAll !== undefined && requiresAll.length > 0) return hasAll;
    return true;
  }, [requires, requiresAny, requiresAll, hasSingle, hasAny, hasAll]);

  const isEditable = editableProp !== undefined ? editableProp : permissionEditable;

  return <>{isEditable ? children : readOnly}</>;
};
