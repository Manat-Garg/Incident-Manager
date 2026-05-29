import React from "react";
import ReactDOM from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import { PublicClientApplication } from "@azure/msal-browser";
import { MsalProvider } from "@azure/msal-react";
import App from "./app/AppRoot";
import AuthLoader from "./auth/AuthLoader";
import { msalConfig } from "./auth/authConfig";
import { setAccessToken } from "./auth/tokenManager";
import { recordTokenRefresh } from "./rbac/refresh";
import { AuthSessionProvider } from "./rbac/provider";

const API_TOKEN_REDIRECT_ATTEMPTED_KEY = "msal.apiToken.redirectAttempted";

const msalInstance = new PublicClientApplication(msalConfig);

async function startApp() {
  await msalInstance.initialize();
  try {
    const redirectResult = await msalInstance.handleRedirectPromise();

    if (redirectResult?.accessToken) {
      setAccessToken(redirectResult.accessToken);
      recordTokenRefresh(redirectResult.expiresOn?.getTime());
      sessionStorage.removeItem(API_TOKEN_REDIRECT_ATTEMPTED_KEY);
    }
  } catch (error) {
    // swallow
  }

  ReactDOM.createRoot(document.getElementById("root") as HTMLElement).render(
    <React.StrictMode>
      <BrowserRouter>
        <MsalProvider instance={msalInstance}>
          <AuthLoader>
            <AuthSessionProvider>
              <App />
            </AuthSessionProvider>
          </AuthLoader>
        </MsalProvider>
      </BrowserRouter>
    </React.StrictMode>
  );
}
startApp().catch(() => { });
