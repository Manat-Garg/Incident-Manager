import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import PeoplePicker from "../../../../components/common/PeoplePicker";
import type { ActionItem } from "../../../../types/actionItem";
import type { PeoplePickerUser } from "../../../../types/peoplePicker";

type ActionItemModalProps =
  | {
    mode: "create";
    defaultAssignee?: string;
    onSubmit: (payload: { title: string; description: string; assignee: string; due_date: string }) => Promise<void>;
    onCancel: () => void;
  }
  | {
    mode: "edit";
    item: ActionItem;
    onSubmit: (payload: { title: string; description: string; assignee: string; due_date: string; status: string }) => Promise<void>;
    onCancel: () => void;
  };

const STATUS_OPTIONS = ["open", "in_progress", "done", "cancelled"];

function assigneeToUser(assignee: string): PeoplePickerUser | null {
  const value = assignee.trim();
  if (!value) return null;
  return {
    id: value,
    displayName: value,
    email: value,
  };
}

export default function ActionItemModal(props: ActionItemModalProps) {
  const { mode, onCancel, onSubmit } = props;
  const item = mode === "edit" ? props.item : null;

  const defaultAssignee = mode === "create" ? props.defaultAssignee ?? "" : "";

  const [title, setTitle] = useState(item?.title ?? "");
  const [description, setDescription] = useState(item?.description ?? "");
  const [assignee, setAssignee] = useState(item?.assignee ?? "");
  const [selectedAssignee, setSelectedAssignee] = useState<PeoplePickerUser | null>(
    () => assigneeToUser(item?.assignee ?? ""),
  );
  const [dueDate, setDueDate] = useState(item?.due_date ?? "");
  const [status, setStatus] = useState(item?.status ?? "open");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  const canSubmit = title.trim().length > 0 && !submitting;

  const handleAssigneeChange = (user: PeoplePickerUser | null) => {
    setSelectedAssignee(user);
    setAssignee(user ? user.email || user.displayName : "");
  };

  const handleSubmit = async () => {
    if (!canSubmit) return;
    setSubmitting(true);
    setError("");
    try {
      if (mode === "create") {
        await onSubmit({ title: title.trim(), description: description.trim(), assignee: assignee.trim(), due_date: dueDate });
      } else {
        await onSubmit({
          title: title.trim(),
          description: description.trim(),
          assignee: assignee.trim(),
          due_date: dueDate,
          status,
        });
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save action item.");
    } finally {
      setSubmitting(false);
    }
  };

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") onCancel();
      if (e.key === "Enter" && (e.metaKey || e.ctrlKey) && canSubmit) {
        e.preventDefault();
        handleSubmit();
      }
    };
    document.addEventListener("keydown", handleKeyDown);
    return () => document.removeEventListener("keydown", handleKeyDown);
  }, [onCancel, canSubmit, handleSubmit]);

  const dialog = (
    <div
      className="action-item-modal-backdrop"
      role="dialog"
      aria-modal="true"
      onClick={(e) => { if (e.target === e.currentTarget) onCancel(); }}
    >
      <div className="action-item-modal action-item-modal-card">
        <div className="action-item-modal-header">
          <h2 className="action-item-modal-title">
            {mode === "create" ? "Create Action Item" : "Edit Action Item"}
          </h2>
          <button className="action-item-modal-close" type="button" onClick={onCancel} aria-label="Close">
            &times;
          </button>
        </div>

        <div className="action-item-modal-body">
          <div className="form-group">
            <label htmlFor="action-item-title" className="form-label">
              Title <span className="form-required">*</span>
            </label>
            <input
              id="action-item-title"
              className="search-input"
              type="text"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="What needs to be done?"
              autoFocus
            />
          </div>

          <div className="form-group">
            <label htmlFor="action-item-description" className="form-label">
              Description
            </label>
            <textarea
              id="action-item-description"
              className="search-input action-item-textarea"
              rows={3}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Provide additional context..."
            />
          </div>

          <div className="form-row">
            <div className="form-group">
              <label htmlFor="action-item-assignee" className="form-label">
                Assignee
              </label>
              <PeoplePicker
                inputId="action-item-assignee"
                value={selectedAssignee}
                onChange={handleAssigneeChange}
                onInputValueChange={(value) => {
                  setSelectedAssignee(null);
                  setAssignee(value);
                }}
                placeholder="Search by name or email..."
                className="action-item-assignee-picker"
              />
            </div>

            <div className="form-group">
              <label htmlFor="action-item-due-date" className="form-label">
                Due Date
              </label>
              <input
                id="action-item-due-date"
                className="search-input"
                type="date"
                value={dueDate}
                onChange={(e) => setDueDate(e.target.value)}
              />
            </div>
          </div>

          {mode === "edit" && (
            <div className="form-group">
              <label htmlFor="action-item-status" className="form-label">
                Status
              </label>
              <select
                id="action-item-status"
                className="filter-select"
                value={status}
                onChange={(e) => setStatus(e.target.value)}
              >
                {STATUS_OPTIONS.map((s) => (
                  <option key={s} value={s}>
                    {s.replace("_", " ")}
                  </option>
                ))}
              </select>
            </div>
          )}

          {error && <div className="form-error">{error}</div>}
        </div>

        <div className="action-item-modal-actions">
          <button
            className="topbar-button ghost"
            type="button"
            onClick={onCancel}
            disabled={submitting}
          >
            Cancel
          </button>
          <button
            className="topbar-button primary"
            type="button"
            onClick={handleSubmit}
            disabled={!canSubmit}
          >
            {submitting ? "Saving..." : mode === "create" ? "Create" : "Save"}
          </button>
        </div>
      </div>
    </div>
  );

  return typeof document !== "undefined" ? createPortal(dialog, document.body) : null;
}
