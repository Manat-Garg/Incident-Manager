import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  Search,
  Plus,
  Users,
  Pencil,
  Trash2,
  X,
  Check,
  Loader2,
  AlertTriangle,
} from "lucide-react";
import PeoplePicker from "../../components/common/PeoplePicker";
import type { PeoplePickerUser } from "../../types/peoplePicker";
import Breadcrumbs from "../../components/navigation/Breadcrumbs";
import {
  listGroups,
  getGroup,
  createGroup,
  updateGroup,
  deleteGroup,
  addMembers,
  removeMember,
} from "../../api/endpoints/bridgeGroups";
import type { BridgeGroup, BridgeGroupDetail, BridgeGroupMember } from "../../types/bridgeGroups";
import { useToast } from "../../hooks/useToast";

function extractErrorMessage(err: unknown): { message: string; isPermissionDenied: boolean } {
  if (err instanceof Error) {
    const msg = err.message.toLowerCase();
    if (msg.includes("permission denied") || msg.includes("forbidden")) {
      return { message: "Permission denied. You do not have access to manage this group.", isPermissionDenied: true };
    }
    if (msg.includes("network") || msg.includes("fetch") || msg.includes("connection")) {
      return { message: "Network error. Please check your connection and try again.", isPermissionDenied: false };
    }
    return { message: err.message, isPermissionDenied: false };
  }
  return { message: "An unexpected error occurred.", isPermissionDenied: false };
}

export default function GroupsPage() {
  const { addToast } = useToast();

  const [groups, setGroups] = useState<BridgeGroup[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [selectedGroupId, setSelectedGroupId] = useState<string | null>(null);
  const [groupDetail, setGroupDetail] = useState<BridgeGroupDetail | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);

  const [searchQuery, setSearchQuery] = useState("");
  const [creating, setCreating] = useState(false);
  const [newGroupName, setNewGroupName] = useState("");

  const [renaming, setRenaming] = useState(false);
  const [renameValue, setRenameValue] = useState("");

  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
  const [deleting, setDeleting] = useState(false);

  const [pickerUser, setPickerUser] = useState<PeoplePickerUser | null>(null);
  const [addingMembers, setAddingMembers] = useState(false);
  const [addErrorMessage, setAddErrorMessage] = useState<string | null>(null);

  const [removingMemberId, setRemovingMemberId] = useState<string | null>(null);
  const [confirmRemoveId, setConfirmRemoveId] = useState<string | null>(null);
  const [removeErrorMessage, setRemoveErrorMessage] = useState<string | null>(null);

  const renameInputRef = useRef<HTMLInputElement>(null);

  const fetchGroups = useCallback(async () => {
    try {
      setLoading(true);
      const res = await listGroups();
      setGroups(res.groups);
      setError(null);
    } catch {
      setError("Failed to load groups");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void fetchGroups();
  }, [fetchGroups]);

  const fetchGroupDetail = useCallback(async (id: string) => {
    try {
      setDetailLoading(true);
      const detail = await getGroup(id);
      setGroupDetail(detail);
    } catch (err) {
      const { message } = extractErrorMessage(err);
      addToast(message, "error");
    } finally {
      setDetailLoading(false);
    }
  }, [addToast]);

  const handleSelectGroup = useCallback(
    (id: string) => {
      setSelectedGroupId(id);
      setRenaming(false);
      setShowDeleteConfirm(false);
      setConfirmRemoveId(null);
      setRemoveErrorMessage(null);
      setAddErrorMessage(null);
      setPickerUser(null);
      void fetchGroupDetail(id);
    },
    [fetchGroupDetail],
  );

  const handleCreateGroup = useCallback(async () => {
    const trimmed = newGroupName.trim();
    if (!trimmed) return;
    try {
      setCreating(true);
      const created = await createGroup({ name: trimmed });
      await fetchGroups();
      setNewGroupName("");
      handleSelectGroup(created.id);
      addToast("Group created", "success");
    } catch (err) {
      const { message } = extractErrorMessage(err);
      if (message.toLowerCase().includes("already exists")) {
        addToast("A group with this name already exists", "error");
      } else {
        addToast(message, "error");
      }
    } finally {
      setCreating(false);
    }
  }, [newGroupName, fetchGroups, handleSelectGroup, addToast]);

  const handleStartRename = useCallback(() => {
    if (!groupDetail) return;
    setRenameValue(groupDetail.name);
    setRenaming(true);
    setTimeout(() => renameInputRef.current?.focus(), 50);
  }, [groupDetail]);

  const handleSaveRename = useCallback(async () => {
    if (!groupDetail || !selectedGroupId) return;
    const trimmed = renameValue.trim();
    if (!trimmed || trimmed === groupDetail.name) {
      setRenaming(false);
      return;
    }
    try {
      const updated = await updateGroup(selectedGroupId, { name: trimmed });
      setGroupDetail(updated);
      await fetchGroups();
      setRenaming(false);
      addToast("Group renamed", "success");
    } catch (err) {
      const { message } = extractErrorMessage(err);
      if (message.toLowerCase().includes("already exists")) {
        addToast("A group with this name already exists", "error");
      } else {
        addToast(message, "error");
      }
    }
  }, [groupDetail, selectedGroupId, renameValue, fetchGroups, addToast]);

  const handleCancelRename = useCallback(() => {
    setRenaming(false);
  }, []);

  const handleDeleteGroup = useCallback(async () => {
    if (!selectedGroupId) return;
    try {
      setDeleting(true);
      await deleteGroup(selectedGroupId);
      setSelectedGroupId(null);
      setGroupDetail(null);
      setShowDeleteConfirm(false);
      await fetchGroups();
      addToast("Group deleted", "success");
    } catch (err) {
      const { message } = extractErrorMessage(err);
      addToast(message, "error");
    } finally {
      setDeleting(false);
    }
  }, [selectedGroupId, fetchGroups, addToast]);

  const existingMemberIds = useMemo(
    () => new Set(groupDetail?.members.map((m) => m.userId) ?? []),
    [groupDetail],
  );

  const isUserAlreadyInGroup = useMemo(
    () => (pickerUser ? existingMemberIds.has(pickerUser.id) : false),
    [pickerUser, existingMemberIds],
  );

  const handleAddMembers = useCallback(async () => {
    if (!selectedGroupId || !pickerUser) return;
    if (existingMemberIds.has(pickerUser.id)) {
      setAddErrorMessage(`${pickerUser.displayName} is already a member of this group.`);
      return;
    }
    try {
      setAddingMembers(true);
      setAddErrorMessage(null);
      await addMembers(selectedGroupId, {
        members: [
          {
            userId: pickerUser.id,
            displayName: pickerUser.displayName,
            email: pickerUser.email,
          },
        ],
      });
      setPickerUser(null);
      await fetchGroupDetail(selectedGroupId);
      await fetchGroups();
      addToast(`${pickerUser.displayName} added to group`, "success");
    } catch (err) {
      const { message } = extractErrorMessage(err);
      setAddErrorMessage(message);
    } finally {
      setAddingMembers(false);
    }
  }, [selectedGroupId, pickerUser, existingMemberIds, fetchGroupDetail, fetchGroups, addToast]);

  const handleRemoveMember = useCallback(
    async (member: BridgeGroupMember) => {
      if (!selectedGroupId) return;
      try {
        setRemovingMemberId(member.id);
        setRemoveErrorMessage(null);
        await removeMember(selectedGroupId, member.id);
        setConfirmRemoveId(null);
        await fetchGroupDetail(selectedGroupId);
        await fetchGroups();
        addToast(`${member.displayName} removed from group`, "success");
      } catch (err) {
        const { message } = extractErrorMessage(err);
        setRemoveErrorMessage(message);
      } finally {
        setRemovingMemberId(null);
      }
    },
    [selectedGroupId, fetchGroupDetail, fetchGroups, addToast],
  );

  const filteredGroups = useMemo(() => {
    if (!searchQuery.trim()) return groups;
    const q = searchQuery.toLowerCase();
    return groups.filter((g) => g.name.toLowerCase().includes(q));
  }, [groups, searchQuery]);

  const selectedGroup = useMemo(
    () => groups.find((g) => g.id === selectedGroupId) ?? null,
    [groups, selectedGroupId],
  );

  return (
    <div className="groups-page-wrapper">
      <div className="groups-page-header">
        <Breadcrumbs items={[{ label: "Home", href: "/" }, { label: "Groups" }]} />
        <h1 className="groups-page-title">Groups</h1>
        <p className="groups-page-subtitle">Manage bridge groups and their members.</p>
      </div>
      <div className="groups-page">
      <div className="groups-panel groups-panel-list">
        <div className="groups-list-header">
          <div className="groups-search">
            <Search className="groups-search-icon" size={16} />
            <input
              type="text"
              className="groups-search-input"
              placeholder="Search groups..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              aria-label="Search groups"
            />
          </div>
          <div className="groups-create-row">
            <input
              type="text"
              className="groups-create-input"
              placeholder="New group name..."
              value={newGroupName}
              onChange={(e) => setNewGroupName(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") void handleCreateGroup();
              }}
              disabled={creating}
              aria-label="New group name"
            />
            <button
              className="groups-create-btn"
              onClick={() => void handleCreateGroup()}
              disabled={creating || !newGroupName.trim()}
              aria-label="Create group"
            >
              {creating ? <Loader2 size={16} className="spin" /> : <Plus size={16} />}
            </button>
          </div>
        </div>

        <div className="groups-list" role="listbox" aria-label="Bridge groups">
          {loading && (
            <div className="groups-loading">
              <Loader2 size={20} className="spin" />
              <span>Loading groups...</span>
            </div>
          )}

          {error && !loading && <div className="groups-error">{error}</div>}

          {!loading && !error && filteredGroups.length === 0 && (
            <div className="groups-empty">
              <Users size={24} />
              <span>{searchQuery ? "No groups match your search" : "No groups yet"}</span>
            </div>
          )}

          {!loading &&
            filteredGroups.map((group) => (
              <button
                key={group.id}
                className={`groups-list-item${selectedGroupId === group.id ? " active" : ""}`}
                onClick={() => handleSelectGroup(group.id)}
                role="option"
                aria-selected={selectedGroupId === group.id}
              >
                <span className="groups-list-item-name">{group.name}</span>
                <span className="groups-list-item-count">{group.memberCount}</span>
              </button>
            ))}
        </div>
      </div>

      <div className="groups-panel groups-panel-detail">
        {!selectedGroup && !detailLoading && (
          <div className="groups-detail-empty">
            <Users size={32} />
            <h3>Select a group</h3>
            <p>Choose a group from the list or create a new one.</p>
          </div>
        )}

        {detailLoading && (
          <div className="groups-loading">
            <Loader2 size={20} className="spin" />
            <span>Loading...</span>
          </div>
        )}

        {groupDetail && !detailLoading && (
          <div className="groups-detail-content">
            <div className="groups-detail-header">
              {renaming ? (
                <div className="groups-rename-row">
                  <input
                    ref={renameInputRef}
                    type="text"
                    className="groups-rename-input"
                    value={renameValue}
                    onChange={(e) => setRenameValue(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === "Enter") void handleSaveRename();
                      if (e.key === "Escape") handleCancelRename();
                    }}
                    maxLength={100}
                    aria-label="Group name"
                  />
                  <button
                    className="groups-rename-save"
                    onClick={() => void handleSaveRename()}
                    disabled={!renameValue.trim()}
                    aria-label="Save rename"
                  >
                    <Check size={16} />
                  </button>
                  <button
                    className="groups-rename-cancel"
                    onClick={handleCancelRename}
                    aria-label="Cancel rename"
                  >
                    <X size={16} />
                  </button>
                </div>
              ) : (
                <div className="groups-detail-title-row">
                  <h2 className="groups-detail-title">{groupDetail.name}</h2>
                  <div className="groups-detail-header-actions">
                    <button
                      className="groups-icon-btn"
                      onClick={handleStartRename}
                      aria-label="Rename group"
                      title="Rename"
                    >
                      <Pencil size={16} />
                    </button>
                    {!showDeleteConfirm ? (
                      <button
                        className="groups-icon-btn groups-icon-btn-danger"
                        onClick={() => setShowDeleteConfirm(true)}
                        aria-label="Delete group"
                        title="Delete"
                      >
                        <Trash2 size={16} />
                      </button>
                    ) : (
                      <div className="groups-delete-confirm">
                        <span>Delete this group?</span>
                        <button
                          className="groups-delete-confirm-yes"
                          onClick={() => void handleDeleteGroup()}
                          disabled={deleting}
                        >
                          {deleting ? <Loader2 size={14} className="spin" /> : "Delete"}
                        </button>
                        <button
                          className="groups-delete-confirm-no"
                          onClick={() => setShowDeleteConfirm(false)}
                          disabled={deleting}
                        >
                          Cancel
                        </button>
                      </div>
                    )}
                  </div>
                </div>
              )}
            </div>

            <div className="groups-members-section">
              <div className="groups-add-member-row">
                <PeoplePicker
                  value={pickerUser}
                  onChange={setPickerUser}
                  placeholder="Search for a person to add..."
                />
                <button
                  className="groups-add-member-btn"
                  onClick={() => void handleAddMembers()}
                  disabled={!pickerUser || addingMembers || isUserAlreadyInGroup}
                  title={isUserAlreadyInGroup ? "User is already a member" : ""}
                >
                  {addingMembers ? <Loader2 size={16} className="spin" /> : "Add"}
                </button>
              </div>

              {isUserAlreadyInGroup && pickerUser && (
                <div className="groups-add-duplicate-warning">
                  <AlertTriangle size={14} />
                  <span>{pickerUser.displayName} is already a member of this group.</span>
                </div>
              )}

              {addErrorMessage && (
                <div className="groups-add-error">
                  <AlertTriangle size={14} />
                  <span>{addErrorMessage}</span>
                  <button className="groups-error-dismiss" onClick={() => setAddErrorMessage(null)} aria-label="Dismiss error">
                    <X size={12} />
                  </button>
                </div>
              )}

              {removeErrorMessage && (
                <div className="groups-add-error">
                  <AlertTriangle size={14} />
                  <span>{removeErrorMessage}</span>
                  <button className="groups-error-dismiss" onClick={() => setRemoveErrorMessage(null)} aria-label="Dismiss error">
                    <X size={12} />
                  </button>
                </div>
              )}

              {groupDetail.members.length === 0 ? (
                <div className="groups-members-empty">
                  <span>No members in this group yet.</span>
                </div>
              ) : (
                <div className="groups-members-table">
                  <table>
                    <thead>
                      <tr>
                        <th>Name</th>
                        <th>Email</th>
                        <th className="groups-members-table-action-col"></th>
                      </tr>
                    </thead>
                    <tbody>
                      {groupDetail.members.map((member) => {
                        const isRemoving = removingMemberId === member.id;
                        const isConfirming = confirmRemoveId === member.id;

                        return (
                          <tr key={member.id}>
                            <td className="groups-members-table-name">{member.displayName}</td>
                            <td className="groups-members-table-email">{member.email}</td>
                            <td className="groups-members-table-action">
                              {isRemoving ? (
                                <span className="groups-remove-loading">
                                  <Loader2 size={14} className="spin" />
                                </span>
                              ) : isConfirming ? (
                                <div className="groups-remove-confirm">
                                  <span>Remove?</span>
                                  <button
                                    className="groups-remove-confirm-yes"
                                    onClick={() => void handleRemoveMember(member)}
                                  >
                                    Yes
                                  </button>
                                  <button
                                    className="groups-remove-confirm-no"
                                    onClick={() => setConfirmRemoveId(null)}
                                  >
                                    No
                                  </button>
                                </div>
                              ) : (
                                <button
                                  className="groups-remove-btn"
                                  onClick={() => setConfirmRemoveId(member.id)}
                                  aria-label={`Remove ${member.displayName}`}
                                  title="Remove"
                                >
                                  <X size={14} />
                                </button>
                              )}
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
    </div>
  );
}
