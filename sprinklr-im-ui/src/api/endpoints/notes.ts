import { request } from "../client";
import type { CreateNoteRequest, Note, NotesResponse } from "../../types/note";

export async function createNote(incidentId: string, payload: CreateNoteRequest): Promise<Note> {
  return request<Note>(`/api/incidents/${incidentId}/notes`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function listNotes(incidentId: string): Promise<Note[]> {
  const response = await request<NotesResponse>(
    `/api/incidents/${incidentId}/notes`,
    { method: "GET" }
  );
  return response.notes;
}
