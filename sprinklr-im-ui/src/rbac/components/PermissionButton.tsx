/**
 * --------------------------------------------------------------------------
 * PermissionButton
 * --------------------------------------------------------------------------
 * A reusable button wrapper that gates button rendering based on backend
 * permissions. This component exists so that every action button in the
 * application can share the same permission-checking logic without
 * duplicating inline `useCan()` calls.
 *
 * WHY CAPABILITY-BASED?
 * ---------------------
 * Buttons represent user capabilities — things the user is allowed to DO.
 * By checking permissions (capabilities) rather than roles or groups, the
 * frontend stays aligned with the backend authorization model. If the backend
 * decides a user should no longer be able to close incidents, it simply
 * removes `incident.close` from their permissions array; the UI updates
 * automatically without any code change.
 *
 * MODES
 * -----
 * - "hidden"   : The button is not rendered at all (default).
 *                Use for destructive or admin-only actions.
 * - "disabled" : The button is rendered but grayed out.
 *                Use when visibility is useful (discoverability) but the
 *                action is temporarily unavailable due to permissions.
 * - "readonly" : Synonym for "hidden" at the button level; included for
 *                semantic consistency with EditableGate.
 *
 * WHY NOT A SECURITY BOUNDARY?
 * ----------------------------
 * A user can always open DevTools and remove the `disabled` attribute or
 * un-hide the button. The backend MUST still validate every API call.
 * This component is purely UX enforcement.
 */

import React, { useMemo } from "react";
import { useCan, useCanAny, useCanAll } from "../hooks";
import type { Permission } from "../types";

type RenderMode = "hidden" | "disabled" | "readonly";

interface PermissionButtonProps
  extends Omit<React.ButtonHTMLAttributes<HTMLButtonElement>, 'onClick' | 'className' | 'type' | 'disabled' | 'title'> {
  /** A single required permission. */
  requires?: Permission;

  /** At least one of these permissions must be present. */
  requiresAny?: Permission[];

  /** All of these permissions must be present. */
  requiresAll?: Permission[];

  /**
   * How to behave when the permission check fails.
   * - "hidden"   : render nothing (default)
   * - "disabled" : render a disabled button with optional tooltip
   * - "readonly" : same as hidden; for semantic consistency
   */
  mode?: RenderMode;

  /**
   * Tooltip text shown when the button is disabled due to missing
   * permissions. Only visible in "disabled" mode.
   */
  disabledTooltip?: string;

  /** Native button props forwarded to the underlying <button>. */
  children: React.ReactNode;
  onClick?: React.MouseEventHandler<HTMLButtonElement>;
  className?: string;
  type?: "button" | "submit" | "reset";
  disabled?: boolean;
  title?: string;
}

export const PermissionButton: React.FC<PermissionButtonProps> = ({
  requires,
  requiresAny,
  requiresAll,
  mode = "hidden",
  disabledTooltip = "You do not have permission to perform this action.",
  children,
  onClick,
  className = "",
  type = "button",
  disabled = false,
  title,
  ...rest
}) => {
  const hasSingle = useCan(requires ?? ("" as Permission));
  const hasAny = useCanAny(requiresAny ?? []);
  const hasAll = useCanAll(requiresAll ?? []);

  const allowed = useMemo(() => {
    if (requires !== undefined) return hasSingle;
    if (requiresAny !== undefined && requiresAny.length > 0) return hasAny;
    if (requiresAll !== undefined && requiresAll.length > 0) return hasAll;
    return true; // no requirements = always allowed
  }, [requires, requiresAny, requiresAll, hasSingle, hasAny, hasAll]);

  if (!allowed && mode === "hidden") {
    return null;
  }

  const isDisabled = !allowed || disabled;
  const computedTitle = !allowed && mode === "disabled" ? disabledTooltip : title;

  return (
    <button
      type={type}
      className={className}
      onClick={onClick}
      disabled={isDisabled}
      title={computedTitle}
      {...rest}
    >
      {children}
    </button>
  );
};
