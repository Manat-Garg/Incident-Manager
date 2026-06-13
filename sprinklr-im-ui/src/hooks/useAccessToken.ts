import { useCallback, useEffect, useState } from "react";
import { InteractionRequiredAuthError, InteractionStatus } from "@azure/msal-browser";
import { useMsal } from "@azure/msal-react";
import { apiTokenRequest } from "../auth/authConfig";
import { setAccessToken, clearAccessToken, setUserDisplayName } from "../auth/tokenManager";
import { dispatchTokenRefreshed, recordTokenRefresh } from "../rbac/refresh";

const API_TOKEN_REDIRECT_ATTEMPTED_KEY = "msal.apiToken.redirectAttempted";

const useAccessToken = () => {
  const { instance, accounts, inProgress } = useMsal();
  const [accessToken, setAccessTokenState] = useState<string | null>(null);
  const [isReady, setIsReady] = useState(false);

  const acquireToken = useCallback(async () => {
    if (inProgress !== InteractionStatus.None) {
      return;
    }

    if (accounts.length === 0) {
      // Do NOT clear the global token here — accounts can be transiently empty
      // during MSAL hydration. Only block rendering via isReady.
      setAccessTokenState(null);
      setIsReady(true);
      return;
    }

    try {
      const resp = await instance.acquireTokenSilent({
        scopes: apiTokenRequest.scopes,
        account: accounts[0],
      });

      setAccessToken(resp.accessToken);
      setUserDisplayName(accounts[0].name || accounts[0].username || null);
      sessionStorage.removeItem(API_TOKEN_REDIRECT_ATTEMPTED_KEY);

      /**
       * Record token freshness so the smart refresh policy can make
       * informed decisions about when to force a new token vs reuse.
       */
      recordTokenRefresh(resp.expiresOn?.getTime());

      /**
       * Notify the RBAC layer that the access token has been refreshed.
       * The auth session provider listens for this event and re-fetches
       * /api/me so that permissions stay synchronized.
       */
      dispatchTokenRefreshed();

      setAccessTokenState(resp.accessToken);
      setIsReady(true);
    } catch (err) {
      const errorCode =
        err && typeof err === "object" && "errorCode" in err
          ? String(err.errorCode)
          : "";
      const shouldTryRedirect =
        err instanceof InteractionRequiredAuthError ||
        errorCode === "monitor_window_timeout";

      if (shouldTryRedirect) {
        const redirectAttempted =
          sessionStorage.getItem(API_TOKEN_REDIRECT_ATTEMPTED_KEY) === "true";

        if (redirectAttempted) {
          setIsReady(true);
          return;
        }

        sessionStorage.setItem(API_TOKEN_REDIRECT_ATTEMPTED_KEY, "true");
        await instance.acquireTokenRedirect({
          scopes: apiTokenRequest.scopes,
          account: accounts[0],
        });
        return;
      }

      setIsReady(true);
    }
  }, [accounts, inProgress, instance]);

  useEffect(() => {
    acquireToken();
  }, [acquireToken]);

  return { token: accessToken, isReady };
};

export default useAccessToken;
