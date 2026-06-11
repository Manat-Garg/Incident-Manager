// Bridge form is actively iterated on — title-only input, Create/Cancel buttons,
// active/inactive status badges. Meeting URL is intentionally omitted: the Teams
// plugin backfills the URL server-side after bridge creation.
import { useState } from "react";
import { Bridge, BridgeInput } from "../../../../types/bridge";
import BridgeCard from "./BridgeCard";
import { PermissionButton } from "../../../../rbac/components/PermissionButton";
import { BRIDGE_MANAGE } from "../../../../rbac/permissions";

type BridgesPanelProps = {
  bridges: Bridge[];
  onAddBridge?: (input: BridgeInput) => Promise<void> | void;
  onJoinBridge?: (bridge: Bridge) => void;
  loading?: boolean;
  bridgeLoading?: boolean;
  bridgeSyncStatus?: "pending" | "failed" | "synced" | "not_linked";
  bridgeSyncError?: string;
};

export default function BridgesPanel({
  bridges,
  onAddBridge,
  onJoinBridge,
  loading = false,
  bridgeLoading = false,
  bridgeSyncStatus = "not_linked",
  bridgeSyncError,
}: BridgesPanelProps) {
  const [showForm, setShowForm] = useState(false);
  const [title, setTitle] = useState("");
  const [url, setUrl] = useState("");

  const activeBridges = bridges.filter((b) => b.active);

  const handleAdd = async () => {
    if (!title.trim() || !url.trim()) return;
    try {
      await onAddBridge?.({
        title: title.trim(),
        provider: "teams",
        url: url.trim(),
      });
      setTitle("");
      setUrl("");
      setShowForm(false);
    } catch {
      // Error is surfaced by the caller (toast in page)
    }
  };

  return (
    <div className="bridges-panel surface-card">
      <div className="table-header">
        <h3>Bridges</h3>
        <span className="badge blue">{activeBridges.length} active</span>
      </div>

      {loading && bridges.length === 0 ? (
        <div className="muted-text section-empty-state">
          Loading bridges...
        </div>
      ) : bridges.length === 0 && bridgeSyncStatus === "pending" ? (
        <div className="integration-empty">
          <span className="muted-text">Creating Teams bridge...</span>
          <span className="badge orange">Pending</span>
        </div>
      ) : bridges.length === 0 && bridgeSyncStatus === "failed" ? (
        <div className="integration-empty">
          <span className="muted-text">Bridge creation failed.</span>
          {bridgeSyncError ? <span className="muted-text">{bridgeSyncError}</span> : null}
          <span className="badge red">Failed</span>
        </div>
      ) : bridges.length === 0 ? (
        <div className="integration-empty">
          <span className="muted-text">No bridge meetings configured.</span>
          <span className="muted-text">Create a bridge to coordinate response.</span>
        </div>
      ) : (
        <div className="bridges-list">
          {activeBridges.map((bridge) => (
            <BridgeCard
              key={bridge.id}
              bridge={bridge}
              isActive={true}
              onJoin={onJoinBridge}
            />
          ))}
        </div>
      )}

      {showForm ? (
        <div className="bridge-add-form">
          <div className="bridge-add-form-fields">
            <input
              className="search-input"
              placeholder="Bridge title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              autoFocus
            />
            <input
              className="search-input"
              placeholder="Meeting URL"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
            />
          </div>
          <div className="integration-actions-row">
            <button
              className="topbar-button"
              type="button"
              onClick={handleAdd}
              disabled={!title.trim() || !url.trim() || bridgeLoading}
            >
              {bridgeLoading ? "Adding..." : "Add Bridge"}
            </button>
            <button className="topbar-button ghost" type="button" onClick={() => setShowForm(false)}>
              Cancel
            </button>
          </div>
        </div>
      ) : (
        <div className="integration-card-actions">
          <PermissionButton
            requires={BRIDGE_MANAGE}
            mode="hidden"
            className="topbar-button"
            onClick={() => setShowForm(true)}
          >
            Add Bridge
          </PermissionButton>
        </div>
      )}
    </div>
  );
}
