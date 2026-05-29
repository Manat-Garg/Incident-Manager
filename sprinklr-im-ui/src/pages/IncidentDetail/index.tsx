import { useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { useIncidentDetail, OperationalMetadata } from "../../features/incident-detail/hooks/useIncidentDetail";
import { useIncidentWorkflow } from "../../features/incident-detail/hooks/useIncidentWorkflow";
import { useToast } from "../../hooks/useToast";
import { Incident } from "../../types/incident";

import BasicDetailsSection from "../../features/incident-detail/components/sections/BasicDetailsSection";
import IncidentLifecyclePanel from "../../features/incident-detail/components/sections/IncidentLifecyclePanel";
import TimelineSection from "../../features/incident-detail/components/sections/TimelineSection";
import JiraExtendedDetailsSection from "../../features/incident-detail/components/integrations/JiraExtendedDetailsSection";
import RCASection from "../../features/incident-detail/components/integrations/RCASection";
import BridgesPanel from "../../features/incident-detail/components/bridge/BridgesPanel";
import TeamSection from "../../features/incident-detail/components/sections/TeamSection";
import ImportantUrlsSection from "../../features/incident-detail/components/sections/ImportantUrlsSection";
import AttachmentsSection from "../../features/incident-detail/components/sections/AttachmentsSection";
import ActionsSection from "../../features/incident-detail/components/sections/ActionsSection";
import CloseCsoModal from "../../features/incident-detail/components/modals/CloseCsoModal";
import StatusTransitionModal from "../../features/incident-detail/components/modals/StatusTransitionModal";
import ToastContainer from "../../components/ui/ToastContainer";

/**
 * --------------------------------------------------------------------------
 * Incident Detail Page — Update Synchronization
 * --------------------------------------------------------------------------
 * This page coordinates incident edits and ensures every change is persisted
 * via PATCH /api/incidents/:id. The backend response is treated as the
 * single source of truth for local state.
 *
 * PAYLOAD STRATEGY
 * ----------------
 * - Only changed fields are sent to the backend.
 * - Full incident objects are never transmitted.
 * - After a successful PATCH, local state is replaced with the backend
 *   response — no manual field merging occurs.
 */

export default function IncidentDetail() {
  const { incidentID } = useParams<{ incidentID: string }>();
  const navigate = useNavigate();
  const { toasts, addToast, removeToast } = useToast();
  const [showStatusModal, setShowStatusModal] = useState(false);
  const { config: workflowConfig } = useIncidentWorkflow();

  const {
    incident,
    participants,
    bridges,
    timelineEntries,
    loading,
    bridgeLoading,
    participantName,
    setParticipantName,
    timelineTitle,
    setTimelineTitle,
    timelineDescription,
    setTimelineDescription,
    isRcaApproved,
    showCloseCsoModal,
    setShowCloseCsoModal,
    activeIncidentId,
    handleAddParticipant,
    handleCloseCsoConfirm,
    handleAddTimelineEntry,
    handleApproveRCA,
    handleUpdateIncident,
    handleUpdateMetadata,
    handleStatusTransition,
    handleAddBridge,
    handleJoinBridge,
    handleUpdateLifecycleTimestamp,
    lifecycleTimestamps,
    derivedMetrics,
    metadata,
  } = useIncidentDetail(incidentID, workflowConfig, (msg) => addToast(msg, "error"));

  const handleSaveBasicDetails = async (
    patch: Partial<Incident>,
    metaPatch: Partial<OperationalMetadata>
  ) => {
    try {
      if (Object.keys(patch).length > 0) {
        await handleUpdateIncident(patch);
      }
      if (Object.keys(metaPatch).length > 0) {
        await handleUpdateMetadata(metaPatch);
      }
      addToast("Incident updated successfully.", "success");
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to save changes.";
      addToast(message, "error");
      throw err;
    }
  };

  const handleUpdateMetadataBatch = async (metaPatch: Partial<OperationalMetadata>) => {
    try {
      await handleUpdateMetadata(metaPatch);
      addToast("Metadata updated successfully.", "success");
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to update metadata.";
      addToast(message, "error");
      throw err;
    }
  };

  const handleOpenRca = () => {
    navigate(`/incident/${activeIncidentId}/rca`);
  };

  const handleStatusSubmit = async (newState: string, description: string) => {
    try {
      await handleStatusTransition(newState, description);
      setShowStatusModal(false);
      addToast(`Status updated to ${newState}.`, "success");
    } catch (err) {
      const message = err instanceof Error ? err.message : `Failed to update status to ${newState}.`;
      addToast(message, "error");
    }
  };

  const handleSaveUrls = async (urls: string[]) => {
    try {
      await handleUpdateIncident({ importantUrls: urls });
      addToast("Links updated successfully.", "success");
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to update links.";
      addToast(message, "error");
      throw err;
    }
  };

  const handleSaveAttachments = async (attachments: import("../../types/attachment").Attachment[]) => {
    try {
      await handleUpdateIncident({ attachments });
      addToast("Attachments updated successfully.", "success");
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to update attachments.";
      addToast(message, "error");
      throw err;
    }
  };

  return (
    <div className="page-content incident-detail">
      {loading && !incident ? (
        <div className="loading-overlay">
          <div className="loading-spinner" />
          <div className="muted-text">Loading incident data...</div>
        </div>
      ) : null}

      <BasicDetailsSection
        incident={incident}
        metadata={metadata}
        workflowConfig={workflowConfig}
        onSave={handleSaveBasicDetails}
        onOpenStatusModal={() => setShowStatusModal(true)}
      />

      <IncidentLifecyclePanel
        lifecycleTimestamps={lifecycleTimestamps}
        derivedMetrics={derivedMetrics}
        workflowConfig={workflowConfig}
        onUpdateTimestamp={handleUpdateLifecycleTimestamp}
        loading={loading}
      />

      <div className="split-grid">
        <div className="card-grid">
          <TimelineSection
            timelineEntries={timelineEntries}
            timelineTitle={timelineTitle}
            timelineDescription={timelineDescription}
            onTimelineTitleChange={setTimelineTitle}
            onTimelineDescriptionChange={setTimelineDescription}
            onAddEntry={handleAddTimelineEntry}
            loading={loading}
          />
          <BridgesPanel
            bridges={bridges}
            onAddBridge={handleAddBridge}
            onJoinBridge={handleJoinBridge}
            loading={loading}
            bridgeLoading={bridgeLoading}
          />
          <JiraExtendedDetailsSection
            incident={incident}
            metadata={metadata}
            onUpdateMetadata={handleUpdateMetadataBatch}
          />
          <RCASection
            isRcaApproved={isRcaApproved}
            onApproveRCA={handleApproveRCA}
            onOpenRca={handleOpenRca}
          />
        </div>

        <div className="card-grid">
          <TeamSection
            participants={participants}
            participantName={participantName}
            onParticipantNameChange={setParticipantName}
            onAddParticipant={handleAddParticipant}
          />
          <ImportantUrlsSection
            urls={incident?.importantUrls ?? []}
            onSave={handleSaveUrls}
          />
          <AttachmentsSection
            incidentId={activeIncidentId}
            attachments={incident?.attachments ?? []}
            onAttachmentsChange={handleSaveAttachments}
          />
          <ActionsSection
            onCloseCso={() => setShowCloseCsoModal(true)}
          />
        </div>
      </div>

      {showCloseCsoModal ? (
        <CloseCsoModal
          activeIncidentId={activeIncidentId}
          incident={incident}
          onCancel={() => setShowCloseCsoModal(false)}
          onConfirm={handleCloseCsoConfirm}
        />
      ) : null}

      {showStatusModal ? (
        <StatusTransitionModal
          incident={incident}
          workflowConfig={workflowConfig}
          onSubmit={handleStatusSubmit}
          onCancel={() => setShowStatusModal(false)}
        />
      ) : null}

      <ToastContainer toasts={toasts} onDismiss={removeToast} />
    </div>
  );
}
