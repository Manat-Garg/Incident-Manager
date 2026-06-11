/**
 * --------------------------------------------------------------------------
 * AppRoot — Application Shell
 * --------------------------------------------------------------------------
 * This component renders the persistent shell (sidebar, topbar) and the
 * routed page content.
 *
 * NAVIGATION VISIBILITY
 * ---------------------
 * Nav items with a `requires` permission are only shown when the user has
 * that permission. Items without a permission requirement are visible to all
 * users. When a user clicks a link to a page they are not authorized for,
 * the route-level PermissionRouteGuard handles it gracefully.
 *
 * ACTION BUTTONS
 * --------------
 * The "Create Incident" button is gated by the incident.create permission
 * because it is an action, not navigation. A user without this permission
 * should not see a button that opens a form they cannot submit.
 *
 * ROUTE PROTECTION
 * ----------------
 * Actual page access is controlled by PermissionRouteGuard inside AppRoutes.
 * The backend remains the final authority for all authorization decisions.
 */

import { useEffect, useMemo, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import "./App.css";
import { AppRoutes } from "./AppRoutes";
import { routeConfigs } from "./routeConfig";
import type { RouteConfig } from "./routeConfig";
import { useAuthSessionContext } from "../rbac/store";
import { can } from "../rbac/evaluators";
import type { Permission } from "../rbac/types";
import { INCIDENT_CREATE } from "../rbac/permissions";
import CreateCSOButton from "../features/quick-incident/components/CreateCSOButton";
import QuickIncidentModal from "../features/quick-incident/components/QuickIncidentModal";
import UserProfileBadge from "../components/ui/UserProfileBadge";

function isNavActive(item: RouteConfig, pathname: string): boolean {
  if (pathname === item.path) return true;
  if (item.matchPrefix && pathname.startsWith(item.matchPrefix)) return true;
  return false;
}

/**
 * Build the list of nav items from the centralized route config.
 * Items with a `requires` permission are only shown when the user has it.
 * While loading or when no session exists, all nav items are shown (route
 * guards handle unauthorized access).
 */
function getNavItems(permissions: Permission[] | undefined, isLoading: boolean, hasSession: boolean): RouteConfig[] {
  if (isLoading || !hasSession) {
    return routeConfigs.filter((config) => config.showInNav);
  }
  return routeConfigs.filter((config) => {
    if (!config.showInNav) return false;
    if (config.requires) {
      return can(permissions!, config.requires);
    }
    return true;
  });
}

export default function App() {
  const location = useLocation();
  const navigate = useNavigate();
  const [themeMode, setThemeMode] = useState<"light" | "dark">("light");
  const [accentTheme, setAccentTheme] = useState("default");
  const [isQuickModalOpen, setIsQuickModalOpen] = useState(false);

  /**
   * Re-use the centralized evaluator for action buttons so that the
   * "Create Incident" button disappears when the user lacks incident.create.
   */
  const { session, isLoading } = useAuthSessionContext();

  const navItems = useMemo(
    () => getNavItems(session?.permissions, isLoading, !!session),
    [session?.permissions, isLoading, session],
  );

  const canCreateIncident = useMemo(() => {
    if (isLoading || !session) return false;
    return can(session.permissions, INCIDENT_CREATE);
  }, [session, isLoading]);

  useEffect(() => {
    document.documentElement.dataset.theme = themeMode;
  }, [themeMode]);

  useEffect(() => {
    document.documentElement.dataset.accent = accentTheme;
  }, [accentTheme]);

  const isRcaRoute = location.pathname.includes("/rca");

  return (
    <div className="app-shell">
      <header className="app-topbar">
        <div className="topbar-left">
          <div className="brand-block topbar-brand">
            <div className="brand-mark">IM</div>
            <div>
              <div className="brand-title">Incident Manager</div>
              <div className="brand-subtitle">Incident Operations</div>
            </div>
          </div>
        </div>
        <div className="topbar-actions">
          <div className="theme-controls">
            <button
              className={`theme-switch ${themeMode === "dark" ? "is-dark" : ""}`}
              type="button"
              onClick={() => setThemeMode((prev) => (prev === "light" ? "dark" : "light"))}
              aria-label={`Switch to ${themeMode === "light" ? "dark" : "light"} mode`}
              title={`Switch to ${themeMode === "light" ? "dark" : "light"} mode`}
            >
              <span className="theme-switch-thumb" />
            </button>
            <select
              className="theme-select theme-select-compact"
              value={accentTheme}
              onChange={(event) => setAccentTheme(event.target.value)}
              aria-label="Select theme"
            >
              <option value="default">Default</option>
              <option value="saffron">Saffron</option>
              <option value="verdant">Verdant</option>
              <option value="petal">Petal</option>
            </select>
          </div>
          {canCreateIncident && (
            <CreateCSOButton onClick={() => setIsQuickModalOpen(true)} />
          )}
          <UserProfileBadge />
        </div>
      </header>

      <div className="app-body">
        <aside className="app-sidebar">
          <nav className="nav-stack">
            {navItems.map((item) => {
              const Icon = item.icon;
              return (
                <Link
                  key={item.path}
                  to={item.path}
                  className={`nav-item ${isNavActive(item, location.pathname) ? "active" : ""}`}
                >
                  {Icon && <Icon className="nav-item-icon" size={18} strokeWidth={1.8} />}
                  {item.label}
                </Link>
              );
            })}
          </nav>
        </aside>

        <main className="app-main">
          <section className={`app-content ${isRcaRoute ? "app-content-plain" : ""}`}>
            <AppRoutes />
          </section>
        </main>
      </div>

      <QuickIncidentModal isOpen={isQuickModalOpen} onClose={() => setIsQuickModalOpen(false)} />
    </div>
  );
}
