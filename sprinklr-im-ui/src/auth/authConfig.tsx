import type { Configuration } from "@azure/msal-browser";

function requireEnv(key: keyof ImportMetaEnv): string {
  const value = import.meta.env[key];
  if (!value) {
    throw new Error(`Missing required env var: ${key}`);
  }
  return value;
}

/**
 * Azure App Registration values
 */
const CLIENT_ID = requireEnv("VITE_AAD_CLIENT_ID");
const TENANT_ID = requireEnv("VITE_AAD_TENANT_ID");
const REDIRECT_URI = requireEnv("VITE_AAD_REDIRECT_URI");

/**
 * Scope exposed by backend API (Expose an API -> scope)
 */
const API_SCOPE =
  (import.meta.env.VITE_AAD_API_SCOPE as string | undefined) ||
  `api://${CLIENT_ID}/access`;

/**
 * MSAL configuration
 */
export const msalConfig: Configuration = {
  auth: {
    clientId: CLIENT_ID,
    authority: `https://login.microsoftonline.com/${TENANT_ID}/v2.0`,
    redirectUri: REDIRECT_URI,
  },
  cache: {
    cacheLocation: "localStorage",
    storeAuthStateInCookie: true,
  },
};

/**
 * Backend API token. The backend exchanges this token for Graph via OBO.
 */
export const loginRequest = {
  scopes: [
    // Standard OpenID scopes
    "openid",
    "profile",
    "email",

    // - Backend API scope
    API_SCOPE,
  ],
  prompt: "select_account",
};

export const apiTokenRequest = {
  scopes: [API_SCOPE],
};

export const apiScope = API_SCOPE;
