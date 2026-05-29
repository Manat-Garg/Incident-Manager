/**
 * --------------------------------------------------------------------------
 * AppRoot — Application Shell
 * --------------------------------------------------------------------------
 * This component renders the persistent shell (sidebar, topbar) and the
 * routed page content.
 *
 * NAVIGATION VISIBILITY
 * ---------------------
 * All navigation links in the sidebar are visible to every user. There is
 * no permission-based filtering of the nav bar. This is intentional:
 * users should be able to see what exists in the application, even if they
 * cannot access every page. When a user clicks a link to a page they are
 * not authorized for, the route-level PermissionRouteGuard handles it
 * gracefully (redirects to /unauthorized or shows a 403 page).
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
import { INCIDENT_CREATE } from "../rbac/permissions";
import CreateCSOButton from "../features/quick-incident/components/CreateCSOButton";
import QuickIncidentModal from "../features/quick-incident/components/QuickIncidentModal";

function isNavActive(item: RouteConfig, pathname: string): boolean {
  if (pathname === item.path) return true;
  if (item.matchPrefix && pathname.startsWith(item.matchPrefix)) return true;
  return false;
}

/**
 * Build the list of nav items from the centralized route config.
 * Navigation is intentionally NOT filtered by permissions — every user
 * sees all nav links. Route guards handle unauthorized access.
 */
const navItems = routeConfigs.filter((config) => config.showInNav);

export default function App() {
  const location = useLocation();
  const navigate = useNavigate();
  const [themeMode, setThemeMode] = useState<"light" | "dark">("light");
  const [accentTheme, setAccentTheme] = useState("cobalt");
  const [isQuickModalOpen, setIsQuickModalOpen] = useState(false);

  /**
   * Re-use the centralized evaluator for action buttons so that the
   * "Create Incident" button disappears when the user lacks incident.create.
   */
  const { session, isLoading } = useAuthSessionContext();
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
              <div className="brand-title">INCIDENT</div>
              <div className="brand-subtitle">MANAGER</div>
            </div>
          </div>
          <div className="topbar-page-info">
            <h1>Incident Manager</h1>
            <p>Real-time operations overview · Sprinklr Platform</p>
          </div>
        </div>
        <div className="topbar-actions">
          <div className="last-updated">
            {/* TODO : wire to API */}
            <span>Last updated</span>
            <strong>Mar 31, 11:42 AM</strong>
          </div>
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
              <option value="cobalt">Cobalt</option>
              <option value="saffron">Saffron</option>
              <option value="verdant">Verdant</option>
              <option value="petal">Petal</option>
            </select>
          </div>
          {canCreateIncident && (
            <CreateCSOButton onClick={() => setIsQuickModalOpen(true)} />
          )}
        </div>
      </header>

      <div className="app-body">
        <aside className="app-sidebar">
          <button
            className="pill alert-pill"
            type="button"
            onClick={() => navigate("/incidents")}
          >
            {/* TODO : wire to API */}
            67 Active Incidents
          </button>
          <nav className="nav-stack">
            {navItems.map((item) => (
              <Link
                key={item.path}
                to={item.path}
                className={`nav-item ${isNavActive(item, location.pathname) ? "active" : ""}`}
              >
                {item.label}
              </Link>
            ))}
          </nav>
          {canCreateIncident && (
            <CreateCSOButton
              onClick={() => navigate("/incident/new")}
              className="primary-pill"
            />
          )}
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
