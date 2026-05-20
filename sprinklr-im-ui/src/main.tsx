import React from "react";
import ReactDOM from "react-dom/client";
import { PublicClientApplication } from "@azure/msal-browser";
import { MsalProvider } from "@azure/msal-react";
import App from "./app/AppRoot";
import AuthLoader from "./auth/AuthLoader";
import { msalConfig } from "./auth/authConfig";
import { setAccessToken } from "./services/incidents";

const API_TOKEN_REDIRECT_ATTEMPTED_KEY = "msal.apiToken.redirectAttempted";

const msalInstance = new PublicClientApplication(msalConfig);

async function startApp() {
  await msalInstance.initialize();
  try {
    const redirectResult = await msalInstance.handleRedirectPromise();
    if (redirectResult?.accessToken) {
      localStorage.setItem("access_token", redirectResult.accessToken);
      setAccessToken(redirectResult.accessToken);
      sessionStorage.removeItem(API_TOKEN_REDIRECT_ATTEMPTED_KEY);
    }
  } catch (error) {
    console.error("MSAL redirect error", error);
  }

  ReactDOM.createRoot(document.getElementById("root") as HTMLElement).render(
    <React.StrictMode>
      <MsalProvider instance={msalInstance}>
        <AuthLoader>
          <App />
        </AuthLoader>
      </MsalProvider>
    </React.StrictMode>
  );
}
startApp().catch((error) => {
  console.error("Failed to initialize MSAL", error);
});
