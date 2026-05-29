/**
 * --------------------------------------------------------------------------
 * Unauthorized Page (403)
 * --------------------------------------------------------------------------
 * Rendered when an authenticated user attempts to access a route for which
 * they lack the required backend permissions.
 *
 * IMPORTANT: This is a UX affordance, not a security boundary. The backend
 * remains the final authority and will reject unauthorized API requests
 * regardless of what the frontend displays.
 */

import { Link } from "react-router-dom";

export default function Unauthorized() {
  return (
    <div className="unauthorized-container">
      <h1 className="unauthorized-code">403</h1>
      <h2 className="unauthorized-title">Access Denied</h2>
      <p className="unauthorized-message">
        You do not have permission to view this page. If you believe this is
        an error, contact your administrator.
      </p>
      <p className="unauthorized-hint">
        Frontend route protection is UX-only. The backend remains the source of
        truth for all authorization decisions.
      </p>
      <Link to="/" className="topbar-button primary unauthorized-back-btn">
        Back to Dashboard
      </Link>
    </div>
  );
}
