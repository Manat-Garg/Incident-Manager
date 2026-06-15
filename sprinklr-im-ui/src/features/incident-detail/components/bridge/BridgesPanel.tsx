import { useState } from "react";
import type { Bridge, ParticipantResult } from "../../../../types/bridge";
import type { PeoplePickerUser } from "../../../../types/peoplePicker";
import { PermissionButton } from "../../../../rbac/components/PermissionButton";
import { BRIDGE_MANAGE } from "../../../../rbac/permissions";
import CreateBridgeModal from "./CreateBridgeModal";
import ManageParticipantsModal from "./ManageParticipantsModal";

type BridgesPanelProps = {
  bridges: Bridge[];
  incidentId: string;
  onCreateBridge: (
    name: string,
    groupIds: string[],
    individuals: PeoplePickerUser[]
  ) => Promise<void>;
  onAddParticipants: (
    bridgeId: string,
    groupIds: string[],
    individuals: PeoplePickerUser[]
  ) => Promise<ParticipantResult | null>;
  onJoinBridge: (bridge: Bridge) => void;
  loading?: boolean;
  bridgeLoading?: boolean;
  bridgeSyncStatus?: "pending" | "failed" | "synced" | "not_linked";
  bridgeSyncError?: string;
};

export default function BridgesPanel({
  bridges,
  incidentId,
  onCreateBridge,
  onAddParticipants,
  onJoinBridge,
  loading = false,
  bridgeLoading = false,
  bridgeSyncStatus = "not_linked",
  bridgeSyncError,
}: BridgesPanelProps) {
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [managingBridge, setManagingBridge] = useState<Bridge | null>(null);

  const handleCreate = async (
    name: string,
    groupIds: string[],
    individuals: PeoplePickerUser[]
  ) => {
    await onCreateBridge(name, groupIds, individuals);
    setShowCreateModal(false);
  };

  const handleManageSubmit = async (
    bridgeId: string,
    groupIds: string[],
    individuals: PeoplePickerUser[]
  ): Promise<ParticipantResult | null> => {
    return onAddParticipants(bridgeId, groupIds, individuals);
  };

  return (
    <div className="bridges-panel surface-card">
      <div className="bridges-panel-header">
        <h3>Active Bridges</h3>
        <PermissionButton
          requires={BRIDGE_MANAGE}
          mode="hidden"
          className="topbar-button"
          onClick={() => setShowCreateModal(true)}
        >
          Add More
        </PermissionButton>
      </div>

      {loading && bridges.length === 0 ? (
        <div className="muted-text section-empty-state">Loading bridges...</div>
      ) : bridges.length === 0 && bridgeSyncStatus === "pending" ? (
        <div className="integration-empty">
          <span className="muted-text">Creating bridge...</span>
          <span className="badge orange">Pending</span>
        </div>
      ) : bridges.length === 0 && bridgeSyncStatus === "failed" ? (
        <div className="integration-empty">
          <span className="muted-text">Bridge creation failed.</span>
          {bridgeSyncError ? (
            <span className="muted-text">{bridgeSyncError}</span>
          ) : null}
          <span className="badge red">Failed</span>
        </div>
      ) : bridges.length === 0 ? (
        <div className="bridges-empty">
          <span className="muted-text">No bridges have been created.</span>
        </div>
      ) : (
        <div className="bridges-list">
          {bridges.map((bridge) => {
            return (
              <div key={bridge.id} className="bridge-list-item">
                <div className="bridge-list-item-info">
                  <span className="bridge-active-dot" aria-hidden="true" title="Active" />
                  <span className="bridge-list-item-name">{bridge.title}</span>
                </div>
                <div className="bridge-list-item-actions">
                  {bridge.url && (
                    <button
                      className="topbar-button"
                      onClick={() => onJoinBridge(bridge)}
                    >
                      Join Bridge
                    </button>
                  )}
                  <PermissionButton
                    requires={BRIDGE_MANAGE}
                    mode="hidden"
                    className="topbar-button ghost"
                    onClick={() => setManagingBridge(bridge)}
                  >
                    Manage Participants
                  </PermissionButton>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {showCreateModal && (
        <CreateBridgeModal
          incidentId={incidentId}
          onSubmit={handleCreate}
          onCancel={() => setShowCreateModal(false)}
          loading={bridgeLoading}
        />
      )}

      {managingBridge && (
        <ManageParticipantsModal
          bridge={managingBridge}
          onSubmit={handleManageSubmit}
          onCancel={() => setManagingBridge(null)}
          loading={bridgeLoading}
        />
      )}
    </div>
  );
}
