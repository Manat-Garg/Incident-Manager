export const IM_CORE_BASE_URL =
  (import.meta.env.VITE_IM_CORE_BASE_URL as string | undefined)?.replace(/\/$/, "") || "";

import { getAccessToken, getUserDisplayName } from "../auth/tokenManager";


function buildUrl(path: string, query?: Record<string, string | number | undefined>): string {
  const base = `${IM_CORE_BASE_URL}${path}`;
  if (!query) {
    return base;
  }

  const search = new URLSearchParams();
  Object.entries(query).forEach(([key, value]) => {
    if (value !== undefined && value !== "") {
      search.set(key, String(value));
    }
  });

  const encoded = search.toString();
  return encoded ? `${base}?${encoded}` : base;
}

async function executeRequest(path: string, init?: RequestInit, query?: Record<string, string | number | undefined>): Promise<Response> {
  const token = getAccessToken();
  if (!token) {
    throw new Error("Authentication required: access token is not available.");
  }

  const displayName = getUserDisplayName();

  const isFormData = init?.body instanceof FormData;

  const headers: Record<string, string> = {
    ...(isFormData ? {} : { "Content-Type": "application/json" }),
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...(displayName ? { "X-User-Display-Name": displayName } : {}),
    ...((init?.headers as Record<string, string>) ?? {}),
  };

  const response = await fetch(buildUrl(path, query), {
    ...init,
    headers,
  });

  if (!response.ok) {
    let errorMessage = `Request failed: ${response.status}`;
    const contentType = response.headers.get("content-type") ?? "";
    if (contentType.includes("application/json")) {
      try {
        const errorBody = await response.json();
        if (errorBody && typeof errorBody.error === "string") {
          errorMessage = errorBody.error;
        } else {
          errorMessage = JSON.stringify(errorBody);
        }
      } catch {
        errorMessage = await response.text();
      }
    } else {
      errorMessage = (await response.text()) || errorMessage;
    }
    if (response.status === 401) {
      try {
        window.dispatchEvent(new CustomEvent("im:api401", { detail: { path } }));
      } catch {
        // ignore dispatch errors
      }
    }
    throw new Error(errorMessage);
  }

  return response;
}

export async function request<T>(
  path: string,
  init?: RequestInit,
  query?: Record<string, string | number | undefined>
): Promise<T> {
  const response = await executeRequest(path, init, query);

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json() as Promise<T>;
}

/**
 * Same auth enforcement as {@link request} but returns a Blob.
 * Use this for file downloads instead of manual fetch().
 */
export async function requestBlob(
  path: string,
  init?: RequestInit,
  query?: Record<string, string | number | undefined>
): Promise<Blob> {
  const response = await executeRequest(path, init, query);
  return response.blob();
}
