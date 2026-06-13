import { useState } from "react";
import SummaryTab from "./SummaryTab";
import RCATab from "./RCATab";
import { useParams, useNavigate, useSearchParams } from "react-router-dom";
import { useIncidentDetail, OperationalMetadata } from "../../features/incident-detail/hooks/useIncidentDetail";
import { useIncidentStakeholders } from "../../features/incident-detail/hooks/useIncidentStakeholders";
import { useIncidentWorkflow } from "../../features/incident-detail/hooks/useIncidentWorkflow";
import { useToast } from "../../hooks/useToast";
import { Incident } from "../../types/incident";

import BasicDetailsSection from "../../features/incident-detail/components/sections/BasicDetailsSection";
import IncidentLifecyclePanel from "../../features/incident-detail/components/sections/IncidentLifecyclePanel";
import IncidentQuickActions from "../../features/incident-detail/components/sections/IncidentQuickActions";
import TimelineSection from "../../features/incident-detail/components/sections/TimelineSection";
import JiraExtendedDetailsSection from "../../features/incident-detail/components/integrations/JiraExtendedDetailsSection";
import RCASection from "../../features/incident-detail/components/integrations/RCASection";
// NOTE: BridgesPanel is NOT IMPLEMENTED — ignore bridge-related imports, props, and wiring below
import BridgesPanel from "../../features/incident-detail/components/bridge/BridgesPanel";
import TeamSection from "../../features/incident-detail/components/sections/TeamSection";
import StakeholdersSection from "../../features/incident-detail/components/sections/StakeholdersSection";
import ImportantUrlsSection from "../../features/incident-detail/components/sections/ImportantUrlsSection";
import AttachmentsSection from "../../features/incident-detail/components/sections/AttachmentsSection";
import NotesSection from "../../features/incident-detail/components/sections/NotesSection";
import ActionItemsTab from "../../features/incident-detail/components/sections/ActionItemsTab";
import StatusTransitionModal from "../../features/incident-detail/components/modals/StatusTransitionModal";
import ToastContainer from "../../components/ui/ToastContainer";
import Breadcrumbs from "../../components/navigation/Breadcrumbs";
import { deriveTitleFromUrl } from "../../utils/normalize";

export default function IncidentDetail() {
  const { incidentID } = useParams<{ incidentID: string }>();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const activeTab = searchParams.get("tab") ?? "overview";
  const { toasts, addToast, removeToast } = useToast();
  const [showStatusModal, setShowStatusModal] = useState(false);
  const [savedSummaryText, setSavedSummaryText] = useState(() => {
    // Pre-load from localStorage so RCATab has the summary immediately on first render
    const stored = localStorage.getItem(`im_summary_${incidentID ?? ""}`);
    return stored ?? "";
  });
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
    activeIncidentId,
    handleAddParticipant,
    handleAddTimelineEntry,
    handleCreateNote,
    handleApproveRCA,
    handleUpdateIncident,
    handleUpdateMetadata,
    handleStatusTransition,
    handleAddBridge,
    handleAddBridgeParticipants,
    handleJoinBridge,
    handleUpdateLifecycleTimestamp,
    lifecycleTimestamps,
    derivedMetrics,
    metadata,
    refreshAttachments,
    attachmentsLoading,
    actionItems,
    handleCreateActionItem,
    handleUpdateActionItem,
  } = useIncidentDetail(incidentID, workflowConfig, (msg) => addToast(msg, "error"));

  const {
    stakeholders,
    stakeholdersLoading,
    addStakeholders: handleAddStakeholders,
    removeStakeholder: handleRemoveStakeholder,
  } = useIncidentStakeholders(incidentID, (msg) => addToast(msg, "error"));

  // NOTE: Bridge feature is NOT IMPLEMENTED — all bridge wiring below is placeholder
  const bridgeJob = incident?.integrationJobs?.find((job) => job.provider === "teams" || job.type === "bridge");
  const bridgeSyncStatus = bridgeJob
    ? (bridgeJob.status === "pending" || bridgeJob.status === "running" ? "pending" : bridgeJob.status === "failed" ? "failed" : "synced")
    : bridges.length > 0
      ? "synced"
      : "not_linked";
  const bridgeSyncError = bridgeJob?.last_error;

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

  const handleSaveUrls = async (urls: import("../../features/incident-detail/components/sections/ImportantUrlsSection").LinkItem[]) => {
    try {
      const urlItems = urls.map((item) => ({
        url: item.url,
        title: item.title || deriveTitleFromUrl(item.url),
      }));
      await handleUpdateIncident({ importantUrls: urlItems });
      addToast("Links updated successfully.", "success");
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to update links.";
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

      <Breadcrumbs
        items={[
          { label: "Home", href: "/" },
          { label: "Incidents", href: "/incidents" },
          { label: loading ? "Loading..." : (incident?.displayId ?? incidentID ?? "Unknown") },
        ]}
      />

      <div className="incident-page-title">
        <h2 className="incident-page-title-text">Incident Details</h2>
        <p className="incident-page-title-subtitle">View, manage and investigate an incident</p>
      </div>

      <nav className="incident-tabs">
        {[
          { key: "overview", label: "Overview" },
          { key: "summary", label: "Summary" },
          { key: "rca", label: "RCA" },
          { key: "action-items", label: "Action Items" },
        ].map((tab) => (
          <button
            key={tab.key}
            type="button"
            className={`incident-tab-link${activeTab === tab.key ? " active" : ""}`}
            onClick={() => setSearchParams({ tab: tab.key }, { replace: true })}
          >
            <span className="incident-tab-label">{tab.label}</span>
          </button>
        ))}
      </nav>

      {activeTab === "overview" && (
        <>
          <BasicDetailsSection
            incident={incident}
            metadata={metadata}
            workflowConfig={workflowConfig}
            onSave={handleSaveBasicDetails}
            jiraUrl={incident?.jiraUrl || undefined}
            bridgeUrl={bridges.find((b) => b.active && b.url)?.url || incident?.bridgeUrl || undefined}
          />

          <IncidentLifecyclePanel
            incident={incident}
            lifecycleTimestamps={lifecycleTimestamps}
            derivedMetrics={derivedMetrics}
            workflowConfig={workflowConfig}
            onUpdateTimestamp={handleUpdateLifecycleTimestamp}
            onOpenStatusModal={() => setShowStatusModal(true)}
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
                incidentId={activeIncidentId}
                onCreateBridge={handleAddBridge}
                onAddParticipants={handleAddBridgeParticipants}
                onJoinBridge={handleJoinBridge}
                loading={loading}
                bridgeLoading={bridgeLoading}
                bridgeSyncStatus={bridgeSyncStatus}
                bridgeSyncError={bridgeSyncError}
              />
              <NotesSection
                notes={incident?.notes ?? []}
                onCreateNote={handleCreateNote}
                loading={loading}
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
              <StakeholdersSection
                stakeholders={stakeholders}
                loading={stakeholdersLoading}
                onAdd={handleAddStakeholders}
                onRemove={handleRemoveStakeholder}
              />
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
                loading={attachmentsLoading}
                onRefresh={refreshAttachments}
              />
            </div>
          </div>

          {showStatusModal ? (
            <StatusTransitionModal
              incident={incident}
              workflowConfig={workflowConfig}
              onSubmit={handleStatusSubmit}
              onCancel={() => setShowStatusModal(false)}
            />
          ) : null}
        </>
      )}

      {activeTab === "summary" && (
        <SummaryTab
          incident={incident}
          bridgeStartedAt={bridges[0]?.startedAt}
          onSummarySaved={(text) => setSavedSummaryText(text)}
        />
      )}

      {activeTab === "rca" && (
        <RCATab
          incidentId={activeIncidentId ?? incidentID ?? ""}
          displayId={incident?.displayId ?? incidentID}
          incidentTitle={incident?.title}
          severity={incident?.severity}
          prefilledSummary={savedSummaryText}
        />
      )}

      {activeTab === "action-items" && (
        <ActionItemsTab
          actionItems={actionItems}
          integrationJobs={incident?.integrationJobs}
          loading={loading}
          onCreate={handleCreateActionItem}
          onUpdate={handleUpdateActionItem}
        />
      )}

      <ToastContainer toasts={toasts} onDismiss={removeToast} />
    </div>
  );
}
