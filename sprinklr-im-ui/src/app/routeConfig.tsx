/**
 * --------------------------------------------------------------------------
 * Declarative Route Configuration with Permission Metadata
 * --------------------------------------------------------------------------
 * This file is the SINGLE SOURCE OF TRUTH for:
 *   1. Which routes exist in the application.
 *   2. Which permission(s) each route requires.
 *   3. Which routes appear in the sidebar navigation.
 *
 * By centralizing route definitions here we eliminate duplicated permission
 * logic between the router and the navigation menu. Both the <Routes> tree
 * and the sidebar filter items from the same array.
 *
 * SCALABILITY
 * -----------
 * - Nested routes: add a `children` array (future enhancement).
 * - Lazy loading: swap a static import for React.lazy() — the config shape
 *   does not change.
 * - Dynamic permissions: the backend drives what permissions each user has;
 *   this file only maps static route metadata to those strings.
 *
 * WHY NOT SECURITY?
 * -----------------
 * These permission checks are UX-level convenience. The backend MUST still
 * validate every incoming API request. A malicious user who bypasses the
 * frontend router gains nothing if the backend rejects their calls.
 */

import type { ComponentType } from "react";
import type { Permission } from "../rbac/types";

/* Pages */
import Dashboard from "../pages/Dashboard/index";
import IncidentsList from "../pages/Incidents/index";
import IncidentDetail from "../pages/IncidentDetail";
import CustomerList from "../pages/Customers/CustomerList/index";
import CustomerDetail from "../pages/Customers/CustomerDetail/index";
import CSOPage from "../pages/IncidentForm/index";
import RCAPage from "../pages/RCApage/index";
import AdvancedAnalytics from "../pages/AdvancedAnalytics/index";
import Unauthorized from "../pages/Unauthorized/index";

/* Permission constants */
import {
  INCIDENT_LIST,
  INCIDENT_CREATE,
  INCIDENT_READ,
} from "../rbac/permissions";

export interface RouteConfig {
  /** URL path (react-router compatible). */
  path: string;

  /** Human-readable label used in sidebar navigation. */
  label?: string;

  /** React component to render when the route matches. */
  Component: ComponentType;

  /** A single permission required to access this route. */
  requires?: Permission;

  /** At least one of these permissions must be present. */
  requiresAny?: Permission[];

  /** All of these permissions must be present. */
  requiresAll?: Permission[];

  /** Whether this route should appear in the sidebar nav. */
  showInNav?: boolean;

  /** Prefix used to determine active nav state (e.g. "/incident" covers "/incidents" and "/incident/:id"). */
  matchPrefix?: string;
}

/**
 * Ordered route definitions. React Router matches top-to-bottom, so more
 * specific paths (e.g. /incident/new) must appear before parameterised
 * siblings (e.g. /incident/:incidentID).
 */
export const routeConfigs: RouteConfig[] = [
  {
    path: "/",
    label: "Dashboard",
    Component: Dashboard,
    showInNav: true,
  },
  {
    path: "/incidents",
    label: "Incidents",
    Component: IncidentsList,
    requires: INCIDENT_LIST,
    showInNav: true,
    matchPrefix: "/incident",
  },
  {
    path: "/incident/new",
    label: "Create Incident",
    Component: CSOPage,
    requires: INCIDENT_CREATE,
    showInNav: false,
  },
  {
    path: "/incident/:incidentID",
    Component: IncidentDetail,
    requires: INCIDENT_LIST,
    showInNav: false,
  },
  {
    path: "/incident/:incidentID/rca",
    Component: RCAPage,
    requires: INCIDENT_READ,
    showInNav: false,
  },
  {
    path: "/customers",
    label: "Customers",
    Component: CustomerList,
    showInNav: true,
    matchPrefix: "/customer",
  },
  {
    path: "/customer/:customerId",
    Component: CustomerDetail,
    showInNav: false,
  },
  {
    path: "/insights",
    label: "Insights",
    Component: AdvancedAnalytics,
    showInNav: false,
  },
  {
    path: "/unauthorized",
    label: "Unauthorized",
    Component: Unauthorized,
    showInNav: false,
  },
];
