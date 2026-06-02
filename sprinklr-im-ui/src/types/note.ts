export interface Note {
  id: string;
  text: string;
  author: string;
  createdAt: string;
  updatedAt: string;
  edited: boolean;
}

export interface CreateNoteRequest {
  text: string;
}

export interface NotesResponse {
  notes: Note[];
}
