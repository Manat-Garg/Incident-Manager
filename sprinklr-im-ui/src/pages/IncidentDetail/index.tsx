import { useState } from "react";
import { useParams, useNavigate, useSearchParams } from "react-router-dom";
import { useIncidentDetail, OperationalMetadata } from "../../features/incident-detail/hooks/useIncidentDetail";
import { useIncidentWorkflow } from "../../features/incident-detail/hooks/useIncidentWorkflow";
import { useToast } from "../../hooks/useToast";
import { Incident } from "../../types/incident";

import BasicDetailsSection from "../../features/incident-detail/components/sections/BasicDetailsSection";
import IncidentLifecyclePanel from "../../features/incident-detail/components/sections/IncidentLifecyclePanel";
import IncidentQuickActions from "../../features/incident-detail/components/sections/IncidentQuickActions";
import TimelineSection from "../../features/incident-detail/components/sections/TimelineSection";
import JiraExtendedDetailsSection from "../../features/incident-detail/components/integrations/JiraExtendedDetailsSection";
import RCASection from "../../features/incident-detail/components/integrations/RCASection";
import BridgesPanel from "../../features/incident-detail/components/bridge/BridgesPanel";
import TeamSection from "../../features/incident-detail/components/sections/TeamSection";
import ImportantUrlsSection from "../../features/incident-detail/components/sections/ImportantUrlsSection";
import AttachmentsSection from "../../features/incident-detail/components/sections/AttachmentsSection";
import NotesSection from "../../features/incident-detail/components/sections/NotesSection";
import StatusTransitionModal from "../../features/incident-detail/components/modals/StatusTransitionModal";
import ToastContainer from "../../components/ui/ToastContainer";
import Breadcrumbs from "../../components/navigation/Breadcrumbs";

function deriveTitleFromUrl(url: string): string {
  try {
    const u = new URL(url);
    return u.hostname.replace(/^www\./, "");
  } catch {
    return url;
  }
}

export default function IncidentDetail() {
  const { incidentID } = useParams<{ incidentID: string }>();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const activeTab = searchParams.get("tab") ?? "overview";
  const { toasts, addToast, removeToast } = useToast();
  const [showStatusModal, setShowStatusModal] = useState(false);
  const [summaryEditing, setSummaryEditing] = useState(false);
  const [summaryContent, setSummaryContent] = useState("");
  const [summaryLastSummarized, setSummaryLastSummarized] = useState<string | null>(null);
  const [summaryLastEdited, setSummaryLastEdited] = useState<string | null>(null);
  const [rcaEditing, setRcaEditing] = useState(false);
  const [rcaContent, setRcaContent] = useState("");
  const [rcaLastUpdated, setRcaLastUpdated] = useState<string | null>(null);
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
    handleJoinBridge,
    handleUpdateLifecycleTimestamp,
    lifecycleTimestamps,
    derivedMetrics,
    metadata,
    refreshAttachments,
    attachmentsLoading,
  } = useIncidentDetail(incidentID, workflowConfig, (msg) => addToast(msg, "error"));

  console.log(incident)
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

  const handleSummarize = () => {
    // TODO: Wire to actual summary generation API
    setSummaryContent("Summary generation is not yet connected to the backend.");
    setSummaryLastSummarized(new Date().toLocaleString());
  };

  const handleSaveSummary = () => {
    // TODO: Wire to actual summary save API
    setSummaryLastEdited(new Date().toLocaleString());
    setSummaryEditing(false);
    addToast("Summary saved.", "success");
  };

  const handleSaveRca = () => {
    // TODO: Wire to actual RCA save API
    setRcaLastUpdated(new Date().toLocaleString());
    setRcaEditing(false);
    addToast("RCA saved.", "success");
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

          <IncidentQuickActions
            incident={incident}
            bridges={bridges}
            onJoinBridge={handleJoinBridge}
            jiraTicketUrl={incident?.jiraUrl}
            jiraTicketId={incident?.jiraUrl ? `Ticket #${incident.id}` : undefined}
          />

          <BasicDetailsSection
            incident={incident}
            metadata={metadata}
            workflowConfig={workflowConfig}
            onSave={handleSaveBasicDetails}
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
                onAddBridge={handleAddBridge}
                onJoinBridge={handleJoinBridge}
                loading={loading}
                bridgeLoading={bridgeLoading}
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

          <ToastContainer toasts={toasts} onDismiss={removeToast} />
        </>
      )}

      {activeTab === "summary" && (
        <div className="document-tab">
          <div className="document-tab-header">
            <div>
              <h2 className="document-tab-title">Summary</h2>
              <div className="document-tab-meta">
                {summaryLastSummarized && (
                  <span>Last Summarized: {summaryLastSummarized}</span>
                )}
                {summaryLastEdited && (
                  <span>Last Edited: {summaryLastEdited}</span>
                )}
              </div>
            </div>
            <div className="document-tab-actions">
              {!summaryContent && (
                <button className="topbar-button primary" type="button" onClick={handleSummarize}>
                  Summarize
                </button>
              )}
              {summaryContent && !summaryEditing && (
                <button className="topbar-button" type="button" onClick={() => setSummaryEditing(true)}>
                  Edit
                </button>
              )}
              {summaryEditing && (
                <>
                  <button className="topbar-button primary" type="button" onClick={handleSaveSummary}>
                    Save
                  </button>
                  <button className="topbar-button" type="button" onClick={() => setSummaryEditing(false)}>
                    Cancel
                  </button>
                </>
              )}
            </div>
          </div>

          {summaryContent ? (
            summaryEditing ? (
              <textarea
                className="document-tab-editor"
                value={summaryContent}
                onChange={(e) => setSummaryContent(e.target.value)}
                rows={12}
              />
            ) : (
              <div className="document-tab-content">{summaryContent}</div>
            )
          ) : (
            <div className="document-tab-empty">
              <p className="muted-text">No summary has been generated yet.</p>
              <p className="muted-text">Click "Summarize" to generate an incident summary.</p>
            </div>
          )}
        </div>
      )}

      {activeTab === "rca" && (
        <div className="document-tab">
          <div className="document-tab-header">
            <div>
              <h2 className="document-tab-title">Root Cause Analysis</h2>
              <div className="document-tab-meta">
                {rcaLastUpdated && (
                  <span>Last Updated: {rcaLastUpdated}</span>
                )}
              </div>
            </div>
            <div className="document-tab-actions">
              {!rcaEditing && rcaContent && (
                <button className="topbar-button" type="button" onClick={() => setRcaEditing(true)}>
                  Edit
                </button>
              )}
              {rcaEditing && (
                <>
                  <button className="topbar-button primary" type="button" onClick={handleSaveRca}>
                    Save
                  </button>
                  <button className="topbar-button" type="button" onClick={() => setRcaEditing(false)}>
                    Cancel
                  </button>
                </>
              )}
            </div>
          </div>

          {rcaContent ? (
            rcaEditing ? (
              <textarea
                className="document-tab-editor"
                value={rcaContent}
                onChange={(e) => setRcaContent(e.target.value)}
                rows={12}
              />
            ) : (
              <div className="document-tab-content">{rcaContent}</div>
            )
          ) : (
            <div className="document-tab-empty">
              <p className="muted-text">No RCA document has been written yet.</p>
              <p className="muted-text">Click "Edit" to start documenting the root cause analysis.</p>
              {!rcaEditing && (
                <button className="topbar-button" type="button" onClick={() => setRcaEditing(true)}>
                  Edit
                </button>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
