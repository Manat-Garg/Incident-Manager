import { useState, useCallback } from "react";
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

export default function StakeholdersSection({
  stakeholders,
  loading,
  onAdd,
  onRemove,
}: StakeholdersSectionProps) {
  const [isAdding, setIsAdding] = useState(false);
  const [selectedUsers, setSelectedUsers] = useState<PeoplePickerUser[]>([]);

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

  const handleRemoveStakeholder = useCallback(
    (userId: string) => {
      onRemove(userId);
    },
    [onRemove]
  );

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
                  onClick={() => handleRemoveStakeholder(stakeholder.id)}
                  aria-label={`Remove ${stakeholder.displayName}`}
                >
                  &times;
                </PermissionButton>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
