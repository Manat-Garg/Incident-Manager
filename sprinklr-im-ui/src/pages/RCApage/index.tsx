import { useState, useEffect, useCallback } from "react";
import { useParams, useNavigate } from "react-router-dom";
import RCASection from "../../features/rca/components/RCASection";
import PageLayout from "../../components/layout/PageLayout";
import { getIncidentById } from "../../api/endpoints/incidents";
import { getRCA } from "../../api/endpoints/rca";
import { useToast } from "../../hooks/useToast";
import type { Incident, IncidentDetailApi } from "../../types/incident";
import type { RCA } from "../../types/rca";
import type { StateTimingRecord } from "../../types/timeline";
import { mapIncidentDetailApiToIncident } from "../../features/incidents/mappers/apiToView";

export default function RCAPage() {
  const { incidentID } = useParams<{ incidentID: string }>();
  const navigate = useNavigate();
  const { addToast } = useToast();
  const [openSections, setOpenSections] = useState({
    summary: true,
    timeline: true,
    rootCause: true,
    impact: true,
    actions: true,
    prevention: true,
  });
  const [incident, setIncident] = useState<Incident | null>(null);
  const [rca, setRca] = useState<RCA | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadErr, setLoadErr] = useState<string | null>(null);

  const activeIncidentId = incidentID ?? "INC-UNKNOWN";

  const toggleSection = (key: keyof typeof openSections) => {
    setOpenSections((prev) => ({ ...prev, [key]: !prev[key] }));
  };

  const loadData = useCallback(async () => {
    if (!incidentID) return;
    setLoading(true);
    setLoadErr(null);
    try {
      const [incidentData, rcaData] = await Promise.all([
        getIncidentById(incidentID),
        getRCA(incidentID),
      ]);
      const mapped = mapIncidentDetailApiToIncident(incidentData as IncidentDetailApi);
      setIncident(mapped);
      setRca(rcaData);
    } catch (err) {
      setLoadErr("Failed to load incident or RCA data.");
      addToast("Failed to load RCA data.", "error");
      console.error("RCA page load error:", err);
    } finally {
      setLoading(false);
    }
  }, [incidentID, addToast]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  if (loading) {
    return (
      <PageLayout
        breadcrumbs={[
          { label: "Home", href: "/" },
          { label: "Incidents", href: "/incidents" },
          { label: activeIncidentId },
          { label: "RCA" },
        ]}
        header={{ title: "Root Cause Analysis", subtitle: `${activeIncidentId}` }}
        className="rca-page"
      >
        <div className="rca-tab-loading">
          <div className="loading-spinner" />
          <span className="muted-text">Loading RCA…</span>
        </div>
      </PageLayout>
    );
  }

  if (loadErr) {
    return (
      <PageLayout
        breadcrumbs={[
          { label: "Home", href: "/" },
          { label: "Incidents", href: "/incidents" },
          { label: activeIncidentId },
          { label: "RCA" },
        ]}
        header={{ title: "Root Cause Analysis", subtitle: `${activeIncidentId}` }}
        className="rca-page"
      >
        <div className="rca-tab-loading">
          <span className="muted-text">{loadErr}</span>
          <button className="topbar-button" type="button" onClick={loadData}>
            Retry
          </button>
        </div>
      </PageLayout>
    );
  }

  const rcaSummary = rca?.content?.summary ?? "";
  const rcaDescription = rca?.content?.description ?? "";
  const isApproved = rca?.status === "approved";
  const approvedBy = rca?.approved_by;
  const approvedAt = rca?.approved_at;
  const displayTitle = incident?.title ?? "Untitled Incident";
  const displaySev = incident?.severity ?? "SEV3";
  const sevClass = displaySev === "SEV1" ? "red" : displaySev === "SEV2" ? "orange" : "blue";

  // Real timeline data from incident state timing records
  const stateTimings: StateTimingRecord[] = incident?.stateTimingRecords ?? [];
  const hasTimeline = stateTimings.length > 0;

  // Real action items from incident metadata extended details
  const incidentWithMetadata = incident as (typeof incident & {
    metadata?: { extended_details?: { causes?: string[] } };
  });
  const incidentMetadata = incidentWithMetadata?.metadata;
  const causes: string[] = incidentMetadata?.extended_details?.causes ?? [];
  const hasCauses = Array.isArray(causes) && causes.length > 0;

  return (
    <PageLayout
      breadcrumbs={[
        { label: "Home", href: "/" },
        { label: "Incidents", href: "/incidents" },
        { label: activeIncidentId, href: `/incident/${activeIncidentId}` },
        { label: "RCA" },
      ]}
      header={{
        title: "Root Cause Analysis",
        subtitle: `${activeIncidentId} · ${displaySev}`,
        metadata: (
          <>
            <span className={`badge ${sevClass}`}>{displaySev}</span>
            <span className="rca-pill">{isApproved ? "Approved" : "Draft"}</span>
          </>
        ),
        actions: (
          <>
            <button className="topbar-button" type="button" onClick={() => navigate(`/incident/${activeIncidentId}`)}>
              Back to Incident
            </button>
          </>
        ),
      }}
      className="rca-page"
    >
      <div className="rca-hero">
        <div>
          <div className="rca-hero-meta">{activeIncidentId} · {displaySev}</div>
          <h2>{displayTitle}</h2>
          <div className="rca-hero-tags">
            <span>Service: {incident?.service ?? "—"}</span>
            <span>Team: {incident?.team ?? "—"}</span>
            <span>Status: {incident?.state ?? "—"}</span>
          </div>
        </div>
        <div className="rca-generated">
          <span>RCA Status</span>
          <strong>{isApproved ? "Approved" : "Draft"}</strong>
          {approvedBy && (
            <span className="rca-pill">Approved by {approvedBy}</span>
          )}
        </div>
      </div>

      <RCASection
        title="Executive Summary"
        isOpen={openSections.summary}
        onToggle={() => toggleSection("summary")}
      >
        <p className="muted-text">
          {rcaSummary || "No executive summary available yet."}
        </p>
      </RCASection>

      <RCASection
        title="Incident Timeline"
        isOpen={openSections.timeline}
        onToggle={() => toggleSection("timeline")}
        dotVariant="warn"
      >
        {hasTimeline ? (
          <div className="rca-timeline">
            {stateTimings.map((entry) => {
              const entered = new Date(entry.entered_at);
              const timeStr = entered.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
              return (
                <div className="rca-timeline-row" key={entry.id}>
                  <div className="rca-time">{timeStr}</div>
                  <div className="rca-timeline-content">
                    <span className="rca-tag">{entry.state}</span>
                    <span>
                      {entry.duration_seconds
                        ? `Duration: ${Math.round(entry.duration_seconds)}s`
                        : "In progress"}
                    </span>
                  </div>
                </div>
              );
            })}
          </div>
        ) : (
          <p className="muted-text">No timeline records available.</p>
        )}
      </RCASection>

      <RCASection
        title="Root Cause Analysis"
        isOpen={openSections.rootCause}
        onToggle={() => toggleSection("rootCause")}
        dotVariant="danger"
      >
        <p className="muted-text">
          {rcaDescription || rcaSummary || "No root cause analysis available yet."}
        </p>
        {hasCauses && (
          <div className="rca-alert">
            <strong>Contributing Factors</strong>
            <ul>
              {causes.map((cause, index) => (
                <li key={index}>{cause}</li>
              ))}
            </ul>
          </div>
        )}
      </RCASection>

      <RCASection
        title="Action Items"
        isOpen={openSections.actions}
        onToggle={() => toggleSection("actions")}
        dotVariant="success"
      >
        <p className="muted-text">Action items are managed in the incident detail page.</p>
      </RCASection>

      <RCASection
        title="Prevention & Improvements"
        isOpen={openSections.prevention}
        onToggle={() => toggleSection("prevention")}
      >
        <p className="muted-text">
          {rcaDescription
            ? "See the RCA description above for prevention recommendations."
            : "No prevention recommendations available yet."}
        </p>
      </RCASection>

      <div className="rca-footer">
        <div>
          <strong>RCA Report</strong>
          <div className="muted-text">
            {isApproved
              ? `Approved by ${approvedBy ?? "unknown"} on ${approvedAt ? new Date(approvedAt).toLocaleString() : "—"}`
              : "This RCA is a draft and has not been approved yet."}
          </div>
        </div>
        <div className="rca-footer-actions">
          <button className="topbar-button" type="button" onClick={() => navigate(`/incident/${activeIncidentId}`)}>
            Back to Incident
          </button>
        </div>
      </div>
    </PageLayout>
  );
}
