import { request } from "../client";
import type { PeoplePickerUser } from "../../types/peoplePicker";

export interface DirectoryGroup {
  id: string;
  displayName: string;
  mail: string;
  memberCount?: number;
}

export async function searchDirectoryUsers(
  query: string,
  signal?: AbortSignal,
): Promise<PeoplePickerUser[]> {
  const response = await request<{ users: PeoplePickerUser[] }>(
    "/api/directory/users/search",
    { method: "GET", signal },
    { q: query },
  );
  return response.users;
}

export async function searchDirectoryGroups(
  query: string,
  signal?: AbortSignal,
): Promise<DirectoryGroup[]> {
  const response = await request<{ groups: DirectoryGroup[] }>(
    "/api/directory/groups/search",
    { method: "GET", signal },
    { q: query },
  );
  return response.groups;
}
