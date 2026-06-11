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

/* Permission constants */
import {
  INCIDENT_LIST,
  INCIDENT_CREATE,
  INCIDENT_READ,
  BRIDGE_GROUPS_MANAGE,
} from "../rbac/permissions";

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
import GroupsPage from "../pages/Groups";

/* Icons */
import { LayoutDashboard, Siren, Users, TrendingUp, FilePlus, FileSearch, ShieldAlert, UserCircle } from "lucide-react";
import type { LucideIcon } from "lucide-react";

export interface RouteConfig {
  path: string;
  label?: string;
  icon?: LucideIcon;
  Component: ComponentType;
  requires?: Permission;
  requiresAny?: Permission[];
  requiresAll?: Permission[];
  showInNav?: boolean;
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
    icon: LayoutDashboard,
    Component: Dashboard,
    showInNav: true,
  },
  {
    path: "/incidents",
    label: "Incidents",
    icon: Siren,
    Component: IncidentsList,
    requires: INCIDENT_LIST,
    showInNav: true,
    matchPrefix: "/incident",
  },
  {
    path: "/incident/new",
    label: "Create Incident",
    icon: FilePlus,
    Component: CSOPage,
    requires: INCIDENT_CREATE,
    showInNav: false,
  },
  {
    path: "/incident/:incidentID",
    icon: FileSearch,
    Component: IncidentDetail,
    requires: INCIDENT_LIST,
    showInNav: false,
  },
  {
    path: "/incident/:incidentID/rca",
    icon: FileSearch,
    Component: RCAPage,
    requires: INCIDENT_READ,
    showInNav: false,
  },
  {
    path: "/customers",
    label: "Customers",
    icon: Users,
    Component: CustomerList,
    showInNav: true,
    matchPrefix: "/customer",
  },
  {
    path: "/groups",
    label: "Groups",
    icon: UserCircle,
    Component: GroupsPage,
    requires: BRIDGE_GROUPS_MANAGE,
    showInNav: true,
  },
  {
    path: "/customer/:customerId",
    Component: CustomerDetail,
    showInNav: false,
  },
  {
    path: "/insights",
    label: "Insights",
    icon: TrendingUp,
    Component: AdvancedAnalytics,
    showInNav: false,
  },
  {
    path: "/unauthorized",
    label: "Unauthorized",
    icon: ShieldAlert,
    Component: Unauthorized,
    showInNav: false,
  },
];
