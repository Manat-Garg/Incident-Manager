import { useCallback, useEffect, useState } from "react";
import { InteractionRequiredAuthError, InteractionStatus } from "@azure/msal-browser";
import { useMsal } from "@azure/msal-react";
import { apiTokenRequest } from "../auth/authConfig";
import { setAccessToken } from "../services/incidents";

const API_TOKEN_REDIRECT_ATTEMPTED_KEY = "msal.apiToken.redirectAttempted";

const useAccessToken = () => {
  const { instance, accounts, inProgress } = useMsal();
  const [accessToken, setAccessTokenState] = useState<string | null>(null);

  const acquireToken = useCallback(async () => {
    if (inProgress !== InteractionStatus.None) {
      return;
    }

    if (accounts.length === 0) {
      localStorage.removeItem("access_token");
      setAccessToken(null);
      setAccessTokenState(null);
      return;
    }

    try {
      const resp = await instance.acquireTokenSilent({
        scopes: apiTokenRequest.scopes,
        account: accounts[0],
      });

      localStorage.setItem("access_token", resp.accessToken);
      setAccessToken(resp.accessToken);
      sessionStorage.removeItem(API_TOKEN_REDIRECT_ATTEMPTED_KEY);

      setAccessTokenState(resp.accessToken);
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
          return;
        }

        sessionStorage.setItem(API_TOKEN_REDIRECT_ATTEMPTED_KEY, "true");
        await instance.acquireTokenRedirect({
          scopes: apiTokenRequest.scopes,
          account: accounts[0],
        });
        return;
      }
    }
  }, [accounts, inProgress, instance]);

  useEffect(() => {
    acquireToken();
  }, [acquireToken]);

  return accessToken;
};

export default useAccessToken;
