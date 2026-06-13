/**
 * --------------------------------------------------------------------------
 * People Service
 * --------------------------------------------------------------------------
 * Handles user search operations against the backend.
 * All HTTP requests flow through api/client.ts.
 */

import type { PeoplePickerUser } from "../types/peoplePicker";
import { searchUsers as searchUsersApi } from "../api/endpoints/users";
import { searchDirectoryUsers } from "../api/endpoints/directory";

export { searchUsersApi };

export type { PeoplePickerUser };

export class PeopleSearchError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "PeopleSearchError";
  }
}

export async function searchUsers(
  query: string,
  signal?: AbortSignal,
): Promise<PeoplePickerUser[]> {
  const trimmed = query.trim();
  if (!trimmed) {
    return [];
  }

  try {
    const users = await searchDirectoryUsers(trimmed, signal);
    return users ?? [];
  } catch (err) {
    if (err instanceof DOMException && err.name === "AbortError") {
      throw err;
    }
    try {
      const users = await searchUsersApi(trimmed, signal);
      return users ?? [];
    } catch (fallbackErr) {
      if (fallbackErr instanceof DOMException && fallbackErr.name === "AbortError") {
        throw fallbackErr;
      }
    }
    throw new PeopleSearchError(
      err instanceof Error ? err.message : "Failed to search users",
    );
  }
}
