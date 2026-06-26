import { useState, useCallback } from "react";
import RCATab from "./RCATab";
import { useParams, useSearchParams } from "react-router-dom";
import { useIncidentDetail, OperationalMetadata } from "../../features/incident-detail/hooks/useIncidentDetail";
import { useApprovalChain } from "../../features/incident-detail/hooks/useApprovalChain";
import { useIncidentWorkflow } from "../../features/incident-detail/hooks/useIncidentWorkflow";
import { useToast } from "../../hooks/useToast";
import { Incident } from "../../types/incident";

import BasicDetailsSection from "../../features/incident-detail/components/sections/BasicDetailsSection";
import IncidentLifecyclePanel from "../../features/incident-detail/components/sections/IncidentLifecyclePanel";
import TimelineSection from "../../features/incident-detail/components/sections/TimelineSection";
import JiraExtendedDetailsSection from "../../features/incident-detail/components/integrations/JiraExtendedDetailsSection";
import RCASection from "../../features/incident-detail/components/integrations/RCASection";
import BridgesPanel from "../../features/incident-detail/components/bridge/BridgesPanel";
import ApprovalChainSection from "../../features/incident-detail/components/sections/ApprovalChainSection";
import ImportantUrlsSection from "../../features/incident-detail/components/sections/ImportantUrlsSection";
import AttachmentsSection from "../../features/incident-detail/components/sections/AttachmentsSection";
import NotesSection from "../../features/incident-detail/components/sections/NotesSection";
import ActionItemsTab from "../../features/incident-detail/components/sections/ActionItemsTab";
import StatusTransitionModal from "../../features/incident-detail/components/modals/StatusTransitionModal";
import RCAConfirmationModal from "../../features/incident-detail/components/modals/RCAConfirmationModal";
import ToastContainer from "../../components/ui/ToastContainer";
import Breadcrumbs from "../../components/navigation/Breadcrumbs";
import { deriveTitleFromUrl } from "../../utils/normalize";

function formatRelativeTime(value: string | null | undefined) {
  if (!value) return "just now";

  const diffMs = Date.now() - new Date(value).getTime();
  const diffMinutes = Math.max(0, Math.floor(diffMs / 60000));

  if (diffMinutes < 1) return "just now";
  if (diffMinutes < 60) return `${diffMinutes} min ago`;

  const diffHours = Math.floor(diffMinutes / 60);
  if (diffHours < 24) return `${diffHours} hr ago`;

  const diffDays = Math.floor(diffHours / 24);
  return `${diffDays} day${diffDays === 1 ? "" : "s"} ago`;
}

export default function IncidentDetail() {
  const { incidentID } = useParams<{ incidentID: string }>();
  const [searchParams, setSearchParams] = useSearchParams();
  const activeTab = searchParams.get("tab") ?? "overview";
  const { toasts, addToast, removeToast } = useToast();
  const [showStatusModal, setShowStatusModal] = useState(false);
  const [showRcaApprovalModal, setShowRcaApprovalModal] = useState(false);
  const [isCopied, setIsCopied] = useState(false);
  const [isApprovingRca, setIsApprovingRca] = useState(false);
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
    activeIncidentId,
    handleAddParticipant,
    handleCreateNote,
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
    summary,
    summaryStatus,
    summaryVersion,
    summaryLoading,
    summaryUpdatedAt,
    actionItems,
    handleCreateActionItem,
    handleUpdateActionItem,
    handleApproveRCA,
    rcaApprovedBy,
    rcaApprovedAt,
  } = useIncidentDetail(incidentID, workflowConfig, (msg) =>
    addToast(msg, "error"),
  );

  const summaryData = (summary ?? {}) as Record<string, unknown>;

  const handleCopySummary = async () => {
    const sections = [
      ["Current State", summaryData.current_state],
      ["What Happened", summaryData.what_happened],
      ["Current Impact", summaryData.current_impact],
      ["Actions Taken", summaryData.actions_taken],
      ["Open Questions", summaryData.open_questions],
      ["Next Steps", summaryData.next_steps],
    ] as Array<[string, unknown]>;

    const text = sections
      .filter(
        ([, value]) => value && (!Array.isArray(value) || value.length > 0),
      )
      .map(
        ([heading, value]) =>
          `## ${heading}\n${Array.isArray(value) ? "- " + (value as string[]).map(String).join("\n- ") : String(value)}`,
      )
      .join("\n\n");

    try {
      await navigator.clipboard.writeText(text);
      setIsCopied(true);
      addToast("Summary copied", "success");
      setTimeout(() => setIsCopied(false), 2000);
    } catch {
      addToast("Failed to copy summary", "error");
    }
  };

  const {
    chain: approvalChain,
    chainLoading,
    addLevel: handleAddLevel,
    removeLevel: handleRemoveLevel,
    addOwners: handleAddLevelOwners,
    removeOwner: handleRemoveLevelOwner,
  } = useApprovalChain(incidentID, (msg) => addToast(msg, "error"));

  // The per-level Approve button does not approve inline — it routes to the RCA
  // tab, where the level's owner reviews and approves the RCA.
  const goToRcaToApprove = useCallback(() => {
    setSearchParams({ tab: "rca" }, { replace: false });
  }, [setSearchParams]);

  // NOTE: Bridge feature is NOT IMPLEMENTED — all bridge wiring below is placeholder
  const bridgeJob = incident?.integrationJobs?.find(
    (job) => job.provider === "teams" || job.type === "bridge",
  );
  const bridgeSyncStatus = bridgeJob
    ? bridgeJob.status === "pending" || bridgeJob.status === "running"
      ? "pending"
      : bridgeJob.status === "failed"
        ? "failed"
        : "synced"
    : bridges.length > 0
      ? "synced"
      : "not_linked";
  const bridgeSyncError = bridgeJob?.last_error;

  const handleSaveBasicDetails = async (
    patch: Partial<Incident>,
    metaPatch: Partial<OperationalMetadata>,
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
      const message =
        err instanceof Error ? err.message : "Failed to save changes.";
      addToast(message, "error");
      throw err;
    }
  };

  const handleConfirmApproveRCA = async () => {
    setIsApprovingRca(true);
    try {
      await handleApproveRCA();
      setShowRcaApprovalModal(false);
      addToast("RCA approved successfully.", "success");
    } catch (err) {
      const message =
        err instanceof Error && err.message
          ? err.message
          : "Failed to approve RCA.";
      addToast(message, "error");
    } finally {
      setIsApprovingRca(false);
    }
  };

  const handleUpdateMetadataBatch = async (
    metaPatch: Partial<OperationalMetadata>,
  ) => {
    try {
      await handleUpdateMetadata(metaPatch);
      addToast("Metadata updated successfully.", "success");
    } catch (err) {
      const message =
        err instanceof Error ? err.message : "Failed to update metadata.";
      addToast(message, "error");
      throw err;
    }
  };

  const handleStatusSubmit = async (newState: string, description: string) => {
    try {
      await handleStatusTransition(newState, description);
      setShowStatusModal(false);
      addToast(`Status updated to ${newState}.`, "success");
    } catch (err) {
      const message =
        err instanceof Error
          ? err.message
          : `Failed to update status to ${newState}.`;
      addToast(message, "error");
    }
  };

  const handleSaveUrls = async (
    urls: import("../../features/incident-detail/components/sections/ImportantUrlsSection").LinkItem[],
  ) => {
    try {
      const urlItems = urls.map((item) => ({
        url: item.url,
        title: item.title || deriveTitleFromUrl(item.url),
      }));
      await handleUpdateIncident({ importantUrls: urlItems });
      addToast("Links updated successfully.", "success");
    } catch (err) {
      const message =
        err instanceof Error ? err.message : "Failed to update links.";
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
          {
            label: loading
              ? "Loading..."
              : (incident?.displayId ?? incidentID ?? "Unknown"),
          },
        ]}
      />

      <div className="incident-page-title">
        <h2 className="incident-page-title-text">Incident Details</h2>
        <p className="incident-page-title-subtitle">
          View, manage and investigate an incident
        </p>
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
            bridgeUrl={
              bridges.find((b) => b.active && b.url)?.url ||
              incident?.bridgeUrl ||
              undefined
            }
          />

          <IncidentLifecyclePanel
            incident={incident}
            lifecycleTimestamps={lifecycleTimestamps}
            derivedMetrics={derivedMetrics}
            workflowConfig={workflowConfig}
            onUpdateTimestamp={handleUpdateLifecycleTimestamp}
            onOpenStatusModal={() => setShowStatusModal(true)}
            mttd={metadata.mttd}
            onUpdateMetadata={handleUpdateMetadataBatch}
            loading={loading}
          />

          <div className="split-grid">
            <div className="card-grid">
              <TimelineSection
                timelineEntries={timelineEntries}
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
                isRcaApproved={incident?.rca_approved ?? false}
                approvedBy={rcaApprovedBy}
                approvedAt={rcaApprovedAt}
                onApproveRCA={() => setShowRcaApprovalModal(true)}
                onOpenRca={() => {
                  setSearchParams({ tab: "rca" }, { replace: true });
                }}
              />
            </div>

            <div className="card-grid">
              <ApprovalChainSection
                chain={approvalChain}
                loading={chainLoading}
                onAddLevel={handleAddLevel}
                onRemoveLevel={handleRemoveLevel}
                onAddOwners={handleAddLevelOwners}
                onRemoveOwner={handleRemoveLevelOwner}
                onApproveLevel={goToRcaToApprove}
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
          {showRcaApprovalModal ? (
            <RCAConfirmationModal
              incidentTitle={incident?.title}
              isSubmitting={isApprovingRca}
              onConfirm={handleConfirmApproveRCA}
              onCancel={() => {
                if (!isApprovingRca) setShowRcaApprovalModal(false);
              }}
            />
          ) : null}
        </>
      )}

      {activeTab === "summary" && (
        <div className="document-tab">
          <div className="document-tab-header">
            <div>
              <h2 className="document-tab-title">Live Summary</h2>
              <p className="muted-text">
                Automatically refreshes every 30 minutes and on demand.
              </p>
            </div>
            <div className="document-tab-actions">
              <div className="muted-text">
                Status: {summaryStatus || "pending"}
              </div>
              <button className="copy-button" onClick={handleCopySummary}>
                {isCopied ? "Copied ✅" : "Copy"}
              </button>
            </div>
          </div>
          {summaryLoading ? (
            <div className="document-tab-empty">
              <p className="muted-text">Loading the latest summary…</p>
            </div>
          ) : summary ? (
            <div className="card-grid">
              <article className="card summary-card summary-card-surface">
                <div className="summary-card-header">
                  <div>
                    <div className="summary-card-eyebrow">
                      Live incident digest
                    </div>
                    <h3 className="card-title summary-card-title">
                      Latest summary
                    </h3>
                    <p className="muted-text summary-card-subtitle">
                      Version {summaryVersion ?? "—"} ·{" "}
                      {summaryStatus || "pending"}
                    </p>
                  </div>
                  <div className="summary-meta-row">
                    <span className="summary-meta-pill summary-meta-pill-blue">
                      🕒 Updated {formatRelativeTime(summaryUpdatedAt)}
                    </span>
                    <span className="summary-meta-pill summary-meta-pill-green">
                      ● {summaryStatus || "pending"}
                    </span>
                  </div>
                </div>

                <div style={{ display: "grid", gap: "0.75rem" }}>
                  {(
                    [
                      ["🧭 Current state", summaryData.current_state],
                      ["📌 What happened", summaryData.what_happened],
                      ["📈 Current impact", summaryData.current_impact],
                      ["✅ Actions taken", summaryData.actions_taken],
                    ] as Array<[string, unknown]>
                  ).map(([label, value]) =>
                    value ? (
                      <section key={label} className="summary-field-card">
                        <strong className="summary-field-label">{label}</strong>
                        <p className="summary-field-copy">{String(value)}</p>
                      </section>
                    ) : null,
                  )}

                  <section className="summary-field-card">
                    <strong className="summary-field-label">
                      ❓ Open questions
                    </strong>
                    <ul className="summary-field-list">
                      {Array.isArray(summaryData.open_questions) &&
                      summaryData.open_questions.length > 0 ? (
                        summaryData.open_questions.map((item, index) => (
                          <li key={`${item}-${index}`}>{String(item)}</li>
                        ))
                      ) : (
                        <li>None noted yet.</li>
                      )}
                    </ul>
                  </section>

                  <section className="summary-field-card">
                    <strong className="summary-field-label">
                      🛠️ Next steps
                    </strong>
                    <ul className="summary-field-list">
                      {Array.isArray(summaryData.next_steps) &&
                      summaryData.next_steps.length > 0 ? (
                        summaryData.next_steps.map((item, index) => (
                          <li key={`${item}-${index}`}>{String(item)}</li>
                        ))
                      ) : (
                        <li>No next steps captured yet.</li>
                      )}
                    </ul>
                  </section>
                  {Array.isArray(summaryData.missing_sources) &&
                    summaryData.missing_sources.length > 0 && (
                      <section className="summary-field-card summary-field-card-warning">
                        <strong className="summary-field-label">
                          ⚠️ Missing sources
                        </strong>
                        <ul className="summary-field-list">
                          {summaryData.missing_sources.map((item, index) => (
                            <li key={`${item}-${index}`}>{String(item)}</li>
                          ))}
                        </ul>
                      </section>
                    )}
                </div>
              </article>
            </div>
          ) : (
            <div className="document-tab-empty">
              <p className="muted-text">
                No summary has been generated yet for this incident.
              </p>
              <p className="muted-text">
                The worker will refresh it when new context is available.
              </p>
            </div>
          )}
        </div>
      )}

      {activeTab === "rca" && (
        <RCATab
          incidentId={activeIncidentId ?? incidentID ?? ""}
          displayId={incident?.displayId ?? incidentID}
          incidentTitle={incident?.title}
          severity={incident?.severity}
          incidentState={incident?.state}
          onCloseIncident={() => handleStatusTransition("closed")}
        />
      )}

      {activeTab === "action-items" && (
        <ActionItemsTab
          actionItems={actionItems}
          integrationJobs={incident?.integrationJobs}
          loading={loading}
          defaultAssignee={metadata.assignee}
          onCreate={handleCreateActionItem}
          onUpdate={handleUpdateActionItem}
        />
      )}

      <ToastContainer toasts={toasts} onDismiss={removeToast} />
    </div>
  );
}
