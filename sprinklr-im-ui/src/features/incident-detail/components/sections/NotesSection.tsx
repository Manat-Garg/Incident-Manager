import { useState } from "react";
import type { Note } from "../../../../types/note";

const PREVIEW_COUNT = 2;

type NotesSectionProps = {
  notes: Note[];
  onCreateNote: (text: string) => Promise<void>;
  loading?: boolean;
};

export default function NotesSection({
  notes,
  onCreateNote,
  loading = false,
}: NotesSectionProps) {
  const [expanded, setExpanded] = useState(false);
  const [isCreating, setIsCreating] = useState(false);
  const [text, setText] = useState("");
  const [saving, setSaving] = useState(false);

  const handleCreate = async () => {
    if (!text.trim() || saving) return;
    setSaving(true);
    try {
      await onCreateNote(text);
      setText("");
      setIsCreating(false);
    } catch {
      // Error is surfaced by the caller
    } finally {
      setSaving(false);
    }
  };

  const handleCancel = () => {
    setText("");
    setIsCreating(false);
  };

  const visibleNotes = expanded ? notes : notes.slice(-PREVIEW_COUNT);

  return (
    <div className="notes-section surface-card">
      <div className="notes-header">
        <span className="notes-title-row">
          <span className="notes-title">Notes</span>
          <span className="badge blue">{notes.length}</span>
        </span>
      </div>

      <div className="notes-content">
        {loading && notes.length === 0 ? (
          <div className="muted-text section-empty-state">Loading notes...</div>
        ) : (
          <>
            {isCreating ? (
              <div className="note-form">
                <textarea
                  className="search-input note-textarea"
                  rows={3}
                  placeholder="Write a note..."
                  value={text}
                  onChange={(e) => setText(e.target.value)}
                  autoFocus
                />
                <div className="note-form-actions">
                  <button
                    className="topbar-button"
                    type="button"
                    onClick={handleCreate}
                    disabled={!text.trim() || saving}
                  >
                    {saving ? "Saving..." : "Save"}
                  </button>
                  <button
                    className="topbar-button ghost"
                    type="button"
                    onClick={handleCancel}
                  >
                    Cancel
                  </button>
                </div>
              </div>
            ) : (
              <div className="note-form-toggle">
                <button
                  className="topbar-button"
                  type="button"
                  onClick={() => setIsCreating(true)}
                >
                  Add Note
                </button>
              </div>
            )}

            {notes.length === 0 ? (
              <div className="muted-text section-empty-state">No notes yet.</div>
            ) : (
              <>
                <div className="notes-list">
                  {visibleNotes.map((note) => (
                    <div key={note.id} className="note-card">
                      <div className="note-card-header">
                        <span className="note-author">{note.author}</span>
                        <span className="note-time">
                          {formatTimestamp(note.createdAt)}
                        </span>
                        {note.edited && (
                          <span className="badge orange note-edited-badge">edited</span>
                        )}
                      </div>
                      <div className="note-text">{note.text}</div>
                    </div>
                  ))}
                </div>
                {notes.length > PREVIEW_COUNT && (
                  <button
                    className="notes-toggle-button"
                    type="button"
                    onClick={() => setExpanded(!expanded)}
                  >
                    {expanded ? "Show Less" : "Show More"}
                  </button>
                )}
              </>
            )}
          </>
        )}
      </div>
    </div>
  );
}

function formatTimestamp(dateStr: string): string {
  const d = new Date(dateStr);
  const time = d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  const date = d.toLocaleDateString([], { month: "short", day: "numeric" });
  return `${date} ${time}`;
}
