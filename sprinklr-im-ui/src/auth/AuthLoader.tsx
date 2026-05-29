import React, { useEffect } from "react";
import { InteractionStatus } from "@azure/msal-browser";
import { useMsal } from "@azure/msal-react";
import { loginRequest } from "./authConfig";
import useAccessToken from "../hooks/useAccessToken";

/**
 * AuthLoader ensures the user is authenticated
 * before rendering the application.
 */
const AuthLoader = ({ children }: { children: React.ReactNode }) => {
  const { instance, inProgress, accounts } = useMsal();
  const isAuthenticated = accounts.length > 0;

  const loginAttempted =
    sessionStorage.getItem("msal.login.attempted") === "true";

  const lastAttemptAt = Number(
    sessionStorage.getItem("msal.login.attemptedAt") || "0"
  );

  const attemptExpired =
    !lastAttemptAt || Date.now() - lastAttemptAt > 10_000;

  /**
   * - Acquire access token silently once user is authenticated
   * This token will be used by the backend for OBO flow.
   */
  const { isReady } = useAccessToken();

  /**
   * - Trigger login redirect if not authenticated
   */
  useEffect(() => {
    if (
      !isAuthenticated &&
      inProgress === InteractionStatus.None &&
      (!loginAttempted || attemptExpired)
    ) {
      sessionStorage.setItem("msal.login.attempted", "true");
      sessionStorage.setItem(
        "msal.login.attemptedAt",
        String(Date.now())
      );

      instance.loginRedirect(loginRequest);
    }
  }, [
    instance,
    isAuthenticated,
    inProgress,
    loginAttempted,
    attemptExpired,
  ]);

  /**
   * - Cleanup flags after successful login
   */
  useEffect(() => {
    if (isAuthenticated && loginAttempted) {
      sessionStorage.removeItem("msal.login.attempted");
      sessionStorage.removeItem("msal.login.attemptedAt");
    }
  }, [isAuthenticated, loginAttempted]);

  /**
   * ✅ Do not render app until authenticated AND token initialization is complete.
   * This prevents AuthSessionProvider from calling /api/me before the access
   * token is available, eliminating the startup race condition.
   */
  if (!isAuthenticated || !isReady) {
    return null;
  }

  return <>{children}</>;
};

export default AuthLoader;
