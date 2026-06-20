import { useState, useCallback, useMemo } from "react";
import { PermissionButton } from "../../../../rbac/components/PermissionButton";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";
import { useAuth } from "../../../../rbac/hooks";
import PeoplePicker from "../../../../components/common/PeoplePicker";
import type { PeoplePickerUser } from "../../../../types/peoplePicker";
import type { ApprovalChain, ApprovalLevel } from "../../../../api/endpoints/approvalChain";

type ApprovalChainSectionProps = {
  chain: ApprovalChain;
  loading: boolean;
  onAddLevel: () => void;
  onRemoveLevel: (level: number) => void;
  onAddOwners: (level: number, users: PeoplePickerUser[]) => void;
  onRemoveOwner: (userId: string) => void;
  onApproveLevel: (level: number) => void;
};

function getInitials(displayName: string): string {
  const parts = displayName.trim().split(/\s+/);
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

function getAvatarColor(id: string): string {
  const colors = ["blue", "purple", "green"];
  let hash = 0;
  for (let i = 0; i < id.length; i++) hash = id.charCodeAt(i) + ((hash << 5) - hash);
  return colors[Math.abs(hash) % colors.length];
}

export default function ApprovalChainSection({
  chain,
  loading,
  onAddLevel,
  onRemoveLevel,
  onAddOwners,
  onRemoveOwner,
  onApproveLevel,
}: ApprovalChainSectionProps) {
  const { user } = useAuth();
  const [addingToLevel, setAddingToLevel] = useState<number | null>(null);
  const [selected, setSelected] = useState<PeoplePickerUser[]>([]);

  const locked = chain.incidentClosed;
  const totalOwners = useMemo(
    () => chain.levels.reduce((n, l) => n + (l.owners?.length ?? 0), 0),
    [chain.levels],
  );

  // Is the current user an owner of a given level?
  const isOwnerOf = useCallback(
    (level: ApprovalLevel) => {
      const email = (user?.email ?? "").toLowerCase();
      const id = user?.id ?? "";
      return (level.owners ?? []).some(
        (o) => (email && o.email.toLowerCase() === email) || (id && o.userId === id),
      );
    },
    [user],
  );

  const handleSelect = useCallback((u: PeoplePickerUser | null) => {
    if (!u) return;
    setSelected((prev) => (prev.some((p) => p.id === u.id) ? prev : [...prev, u]));
  }, []);

  const confirmAdd = useCallback(
    (level: number) => {
      if (selected.length > 0) onAddOwners(level, selected);
      setSelected([]);
      setAddingToLevel(null);
    },
    [selected, onAddOwners],
  );

  return (
    <div className="surface-card stakeholders-section">
      <div className="table-header">
        <div className="table-header-title-group">
          <h3>Owners</h3>
          <span className="badge blue">{totalOwners}</span>
        </div>
        {!locked && (
          <PermissionButton
            requires={INCIDENT_UPDATE}
            mode="hidden"
            className="topbar-button"
            onClick={onAddLevel}
          >
            Add Level
          </PermissionButton>
        )}
      </div>

      {chain.editedPending && (
        <div className="approval-edited-banner muted-text">
          RCA was edited — the next level approval will record the updated RCA.
        </div>
      )}

      {loading && chain.levels.length === 0 ? (
        <div className="muted-text section-empty-state-compact">Loading approval levels...</div>
      ) : chain.levels.length === 0 ? (
        <div className="stakeholders-empty">
          <p className="muted-text">No approval levels yet</p>
          <p className="muted-text stakeholders-empty-subtext">
            Add a level, then assign owners who can approve the RCA at that level.
          </p>
          {!locked && (
            <PermissionButton
              requires={INCIDENT_UPDATE}
              mode="hidden"
              className="topbar-button"
              onClick={onAddLevel}
            >
              Add Level
            </PermissionButton>
          )}
        </div>
      ) : (
        <div className="approval-levels">
          {chain.levels.map((level) => {
            const owners = level.owners ?? [];
            const isPending = level.level === chain.pendingLevel;
            const canApprove = isPending && isOwnerOf(level) && owners.length > 0 && !locked;
            const isHighest = level.level === chain.highestLevel;

            return (
              <div
                key={level.level}
                className={`approval-level ${level.approved ? "approved" : isPending ? "pending" : "locked"}`}
              >
                <div className="approval-level-header">
                  <div className="approval-level-title-group">
                    <span className="approval-level-title">
                      Level {level.level}
                      {isHighest && <span className="badge purple approval-final-badge">Final</span>}
                    </span>
                    {level.approved ? (
                      <span className="approval-status approved">
                        ✓ Approved by {level.approvedByName || level.approvedBy}
                      </span>
                    ) : isPending ? (
                      <span className="approval-status pending">Awaiting approval</span>
                    ) : (
                      <span className="approval-status locked">Pending lower levels</span>
                    )}
                  </div>
                  <div className="approval-level-actions">
                    {canApprove && (
                      <PermissionButton
                        requires={INCIDENT_UPDATE}
                        mode="hidden"
                        className="topbar-button primary"
                        onClick={() => onApproveLevel(level.level)}
                      >
                        Approve
                      </PermissionButton>
                    )}
                    {!locked && !level.approved && (
                      <PermissionButton
                        requires={INCIDENT_UPDATE}
                        mode="hidden"
                        className="topbar-button"
                        onClick={() => {
                          setAddingToLevel(level.level);
                          setSelected([]);
                        }}
                      >
                        Add Owner
                      </PermissionButton>
                    )}
                    {!locked &&
                      isHighest &&
                      owners.length === 0 &&
                      !level.approved &&
                      chain.levels.length > 1 && (
                        <PermissionButton
                          requires={INCIDENT_UPDATE}
                          mode="hidden"
                          className="topbar-button danger"
                          onClick={() => onRemoveLevel(level.level)}
                        >
                          Remove Level
                        </PermissionButton>
                      )}
                  </div>
                </div>

                {addingToLevel === level.level && (
                  <div className="stakeholders-add-area">
                    <PeoplePicker
                      value={null}
                      onChange={handleSelect}
                      placeholder="Search for a person..."
                      className="stakeholders-picker"
                    />
                    {selected.length > 0 && (
                      <div className="stakeholders-selected-list">
                        {selected.map((u) => (
                          <div key={u.id} className="stakeholder-chip">
                            <span className="stakeholder-chip-name">{u.displayName}</span>
                            <button
                              type="button"
                              className="stakeholder-chip-remove"
                              onClick={() => setSelected((p) => p.filter((x) => x.id !== u.id))}
                              aria-label={`Remove ${u.displayName}`}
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
                        onClick={() => confirmAdd(level.level)}
                        disabled={selected.length === 0}
                      >
                        Add {selected.length > 0 ? `(${selected.length})` : ""}
                      </button>
                      <button
                        type="button"
                        className="topbar-button ghost"
                        onClick={() => {
                          setSelected([]);
                          setAddingToLevel(null);
                        }}
                      >
                        Cancel
                      </button>
                    </div>
                  </div>
                )}

                {owners.length === 0 ? (
                  <p className="muted-text approval-level-empty">No owners in this level yet.</p>
                ) : (
                  <ul className="stakeholders-list">
                    {owners.map((o) => (
                      <li key={o.userId} className="stakeholder-row">
                        <div className={`stakeholder-avatar ${getAvatarColor(o.userId)}`}>
                          {getInitials(o.displayName)}
                        </div>
                        <div className="stakeholder-info">
                          <span className="stakeholder-name">{o.displayName}</span>
                          {o.email && <span className="stakeholder-email">{o.email}</span>}
                        </div>
                        {!locked && !level.approved && (
                          <PermissionButton
                            requires={INCIDENT_UPDATE}
                            mode="hidden"
                            className="stakeholder-remove"
                            onClick={() => onRemoveOwner(o.userId)}
                            aria-label={`Remove ${o.displayName}`}
                          >
                            &times;
                          </PermissionButton>
                        )}
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
