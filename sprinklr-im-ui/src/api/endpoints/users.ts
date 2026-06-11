import { request } from "../client";
import type { PeoplePickerUser } from "../../types/peoplePicker";

export async function searchUsers(
  query: string,
  signal?: AbortSignal,
): Promise<PeoplePickerUser[]> {
  const response = await request<{ users: PeoplePickerUser[] }>(
    "/api/users/search",
    { method: "GET", signal },
    { q: query },
  );
  return response.users;
}
