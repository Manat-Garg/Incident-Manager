/**
 * --------------------------------------------------------------------------
 * Application Routes with Pre-Render Permission Guards
 * --------------------------------------------------------------------------
 * This component builds the react-router <Routes> tree from the declarative
 * routeConfig array. Every route that carries permission metadata is wrapped
 * in a <PermissionRouteGuard> layout route.
 *
 * PRE-RENDER PROTECTION
 * ---------------------
 * PermissionRouteGuard is placed as a layout route (element without path).
 * React Router evaluates the layout element BEFORE rendering the child
 * route's element. If the guard renders a loading spinner, a 403 page, or
 * a redirect, the child component is NEVER instantiated. This eliminates
 * flicker and prevents unauthorized pages from mounting at all.
 *
 * WHY NOT A SECURITY BOUNDARY?
 * ----------------------------
 * A determined user can always bypass frontend JavaScript. The backend must
 * validate the Bearer token and enforce authorization on every API endpoint.
 * These route guards exist solely to improve UX by hiding irrelevant UI.
 *
 * LAZY LOADING
 * ------------
 * To lazy-load a page, replace its static import in routeConfig.tsx with:
 *   const Dashboard = React.lazy(() => import("../pages/Dashboard"));
 * Then wrap the <Routes> tree below in <Suspense fallback={...}>.
 * The permission guard still blocks rendering until authorization resolves,
 * so the lazy chunk will not be fetched for unauthorized users.
 */

import { Routes, Route } from "react-router-dom";
import { routeConfigs } from "./routeConfig";
import { PermissionRouteGuard } from "../rbac/components/PermissionRouteGuard";
import Unauthorized from "../pages/Unauthorized";

export function AppRoutes() {
  return (
    <Routes>
      {routeConfigs.map((config) => {
        const needsGuard =
          config.requires !== undefined ||
          (config.requiresAny !== undefined && config.requiresAny.length > 0) ||
          (config.requiresAll !== undefined && config.requiresAll.length > 0);

        /*
         * Routes without permission metadata render directly.
         * This keeps the route tree shallow for public pages.
         */
        if (!needsGuard) {
          return (
            <Route
              key={config.path}
              path={config.path}
              element={<config.Component />}
            />
          );
        }

        /*
         * Routes with permission metadata are wrapped in a layout guard.
         * The guard evaluates permissions BEFORE the page component mounts.
         */
        return (
          <Route
            key={config.path}
            element={
              <PermissionRouteGuard
                requires={config.requires}
                requiresAny={config.requiresAny}
                requiresAll={config.requiresAll}
                unauthorizedElement={<Unauthorized />}
              />
            }
          >
            <Route
              path={config.path}
              element={<config.Component />}
            />
          </Route>
        );
      })}
    </Routes>
  );
}
