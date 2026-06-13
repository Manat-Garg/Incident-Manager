import { useState, useCallback, useEffect, useRef } from "react";
import { createPortal } from "react-dom";
import { PermissionButton } from "../../../../rbac/components/PermissionButton";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";
import PeoplePicker from "../../../../components/common/PeoplePicker";
import type { PeoplePickerUser } from "../../../../types/peoplePicker";
import type { Stakeholder } from "../../../../api/endpoints/stakeholders";

type StakeholdersSectionProps = {
  stakeholders: Stakeholder[];
  loading: boolean;
  onAdd: (users: PeoplePickerUser[]) => void;
  onRemove: (userId: string) => void;
};

function getInitials(displayName: string): string {
  const parts = displayName.trim().split(/\s+/);
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

function getAvatarColor(id: string): string {
  const colors = ["blue", "purple", "green"];
  let hash = 0;
  for (let i = 0; i < id.length; i++) {
    hash = id.charCodeAt(i) + ((hash << 5) - hash);
  }
  return colors[Math.abs(hash) % colors.length];
}

type RemoveConfirmDialogProps = {
  stakeholderName: string;
  isRemoving: boolean;
  onConfirm: () => void;
  onCancel: () => void;
};

function RemoveConfirmDialog({ stakeholderName, isRemoving, onConfirm, onCancel }: RemoveConfirmDialogProps) {
  const removeButtonRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.preventDefault();
        onCancel();
      }
    };
    document.addEventListener("keydown", handleKeyDown);
    removeButtonRef.current?.focus();
    return () => document.removeEventListener("keydown", handleKeyDown);
  }, [onCancel]);

  const dialog = (
    <div
      className="modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="remove-stakeholder-title"
      onClick={(e) => {
        if (e.target === e.currentTarget) onCancel();
      }}
    >
      <div className="modal-card remove-stakeholder-modal">
        <div className="modal-header">
          <h3 id="remove-stakeholder-title">Remove Stakeholder?</h3>
        </div>
        <div className="modal-section">
          <p className="remove-stakeholder-text">
            <strong>{stakeholderName}</strong> will be removed from this incident.
            This action can be reversed by adding them again.
          </p>
        </div>
        <div className="modal-actions">
          <button
            className="topbar-button"
            type="button"
            onClick={onCancel}
            disabled={isRemoving}
          >
            Cancel
          </button>
          <button
            ref={removeButtonRef}
            className="topbar-button danger"
            type="button"
            onClick={onConfirm}
            disabled={isRemoving}
            aria-busy={isRemoving}
          >
            {isRemoving ? "Removing..." : "Remove"}
          </button>
        </div>
      </div>
    </div>
  );

  return typeof document !== "undefined" ? createPortal(dialog, document.body) : null;
}

export default function StakeholdersSection({
  stakeholders,
  loading,
  onAdd,
  onRemove,
}: StakeholdersSectionProps) {
  const [isAdding, setIsAdding] = useState(false);
  const [selectedUsers, setSelectedUsers] = useState<PeoplePickerUser[]>([]);
  const [pendingRemove, setPendingRemove] = useState<{ id: string; name: string } | null>(null);
  const [isRemoving, setIsRemoving] = useState(false);
  const triggerButtonRef = useRef<HTMLButtonElement>(null);

  const safeStakeholders = stakeholders ?? [];
  const existingStakeholderIds = new Set(safeStakeholders.map((s) => s.id));

  const handleSelectUser = useCallback((user: PeoplePickerUser | null) => {
    if (user) {
      setSelectedUsers((prev) => {
        if (prev.some((u) => u.id === user.id)) return prev;
        return [...prev, user];
      });
    }
  }, []);

  const handleRemoveSelected = useCallback((userId: string) => {
    setSelectedUsers((prev) => prev.filter((u) => u.id !== userId));
  }, []);

  const handleConfirmAdd = useCallback(() => {
    if (selectedUsers.length === 0) return;
    const newUsers = selectedUsers.filter((u) => !existingStakeholderIds.has(u.id));
    if (newUsers.length === 0) {
      setSelectedUsers([]);
      setIsAdding(false);
      return;
    }
    onAdd(newUsers);
    setSelectedUsers([]);
    setIsAdding(false);
  }, [selectedUsers, onAdd, existingStakeholderIds]);

  const handleCancelAdd = useCallback(() => {
    setSelectedUsers([]);
    setIsAdding(false);
  }, []);

  const requestRemove = useCallback((userId: string, name: string) => {
    setPendingRemove({ id: userId, name });
  }, []);

  const confirmRemove = useCallback(async () => {
    if (!pendingRemove || isRemoving) return;
    setIsRemoving(true);
    setPendingRemove(null);
    try {
      await onRemove(pendingRemove.id);
    } catch (err) {
      console.error("Failed to remove stakeholder:", pendingRemove.name, err);
    } finally {
      setIsRemoving(false);
    }
  }, [pendingRemove, isRemoving, onRemove]);

  const cancelRemove = useCallback(() => {
    setPendingRemove(null);
  }, []);

  useEffect(() => {
    if (!pendingRemove) {
      triggerButtonRef.current?.focus();
    }
  }, [pendingRemove]);

  return (
    <div className="surface-card stakeholders-section">
      <div className="table-header">
        <div className="table-header-title-group">
          <h3>Stakeholders</h3>
          <span className="badge blue">{safeStakeholders.length}</span>
        </div>
        {!isAdding && (
          <PermissionButton
            requires={INCIDENT_UPDATE}
            mode="hidden"
            className="topbar-button"
            onClick={() => setIsAdding(true)}
          >
            Add Stakeholder
          </PermissionButton>
        )}
      </div>

      {isAdding && (
        <div className="stakeholders-add-area">
          <div className="stakeholders-picker-row">
            <PeoplePicker
              value={null}
              onChange={handleSelectUser}
              placeholder="Search for a person..."
              className="stakeholders-picker"
            />
          </div>

          {selectedUsers.length > 0 && (
            <div className="stakeholders-selected-list">
              {selectedUsers.map((user) => (
                <div key={user.id} className="stakeholder-chip">
                  <span className="stakeholder-chip-name">{user.displayName}</span>
                  <button
                    type="button"
                    className="stakeholder-chip-remove"
                    onClick={() => handleRemoveSelected(user.id)}
                    aria-label={`Remove ${user.displayName}`}
                  >
                    &times;
                  </button>
                </div>
              ))}
            </div>
          )}

          <div className="stakeholders-add-actions">
            <button
              type="button"
              className="topbar-button primary"
              onClick={handleConfirmAdd}
              disabled={selectedUsers.length === 0}
            >
              Add {selectedUsers.length > 0 ? `(${selectedUsers.length})` : ""}
            </button>
            <button
              type="button"
              className="topbar-button ghost"
              onClick={handleCancelAdd}
            >
              Cancel
            </button>
          </div>
        </div>
      )}

      {loading && safeStakeholders.length === 0 ? (
        <div className="muted-text section-empty-state-compact">Loading stakeholders...</div>
      ) : safeStakeholders.length === 0 ? (
        <div className="stakeholders-empty">
          <p className="muted-text">No stakeholders added</p>
          <p className="muted-text stakeholders-empty-subtext">
            Add people to involve them in this incident
          </p>
          <PermissionButton
            requires={INCIDENT_UPDATE}
            mode="hidden"
            className="topbar-button"
            onClick={() => setIsAdding(true)}
          >
            Add Stakeholder
          </PermissionButton>
        </div>
      ) : (
        <ul className="stakeholders-list">
          {safeStakeholders.map((stakeholder) => {
            const initials = getInitials(stakeholder.displayName);
            const avatarColor = getAvatarColor(stakeholder.id);
            return (
              <li key={stakeholder.id} className="stakeholder-row">
                <div className={`stakeholder-avatar ${avatarColor}`}>
                  {initials}
                </div>
                <div className="stakeholder-info">
                  <span className="stakeholder-name">{stakeholder.displayName}</span>
                  {stakeholder.email && (
                    <span className="stakeholder-email">{stakeholder.email}</span>
                  )}
                </div>
                <PermissionButton
                  requires={INCIDENT_UPDATE}
                  mode="hidden"
                  className="stakeholder-remove"
                  onClick={() => requestRemove(stakeholder.id, stakeholder.displayName)}
                  aria-label={`Remove ${stakeholder.displayName}`}
                >
                  &times;
                </PermissionButton>
              </li>
            );
          })}
        </ul>
      )}

      {pendingRemove && (
        <RemoveConfirmDialog
          stakeholderName={pendingRemove.name}
          isRemoving={isRemoving}
          onConfirm={confirmRemove}
          onCancel={cancelRemove}
        />
      )}
    </div>
  );
}
