import { useCallback, useEffect, useRef, useState } from "react";
import { updateOrApproveRCA, getRCA } from "../../api/endpoints/rca";
import { useAuth } from "../../rbac/hooks";

function summaryStorageKey(id: string) { return `im_summary_${id}`; }

function timeAgo(iso: string): string {
  const secs = Math.floor((Date.now() - new Date(iso).getTime()) / 1000);
  if (secs < 60)   return `${secs}s ago`;
  if (secs < 3600) return `${Math.floor(secs / 60)}m ago`;
  return `${Math.floor(secs / 3600)}h ago`;
}

type Approval = { name: string; approvedAt: string };

type Props = {
  incidentId:       string;
  displayId?:       string;
  incidentTitle?:   string;
  severity?:        string | number;
  prefilledSummary?: string;
};

function StatusChip({ status }: { status: string }) {
  const map: Record<string, { label: string; cls: string }> = {
    draft:    { label: "Draft",     cls: "rca-status-draft"     },
    approved: { label: "Approved",  cls: "rca-status-approved"  },
  };
  const s = map[status.toLowerCase()] ?? map.draft;
  return <span className={`rca-tab-status ${s.cls}`}>{s.label}</span>;
}

export default function RCATab({ incidentId, displayId, incidentTitle, severity, prefilledSummary }: Props) {
  const { user } = useAuth();
  const approverName = user?.email ?? "You";

  const [summary,      setSummary]      = useState("");
  const [savedSummary, setSavedSummary] = useState("");
  const [isEditing,    setIsEditing]    = useState(true);
  const [saving,       setSaving]       = useState(false);
  const [saveErr,      setSaveErr]      = useState<string | null>(null);
  const [status,       setStatus]       = useState("draft");
  const [approval,     setApproval]     = useState<Approval | null>(null);
  const [approving,    setApproving]    = useState(false);
  const [loading,      setLoading]      = useState(true);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  // Derived values — declared before the effects that read them (no use-before-define)
  const isLocked = status === "approved";
  const isDirty  = summary !== savedSummary;
  const sev      = String(severity ?? "");
  const sevClass = sev === "SEV1" || sev === "P1" ? "red" : sev === "SEV2" || sev === "P2" ? "orange" : "blue";

  // Load: API content > localStorage > prefilledSummary. Default empty — never
  // seed the editor with fabricated content (a finalised RCA must be real).
  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    getRCA(incidentId)
      .then((data) => {
        if (cancelled) return;
        const s = data.content?.summary
          || localStorage.getItem(summaryStorageKey(incidentId))
          || prefilledSummary
          || "";
        setSummary(s);
        setSavedSummary(s);
        setStatus(data.status ?? "draft");
        if (data.approved_by) {
          setApproval({ name: data.approved_by, approvedAt: data.approved_at ?? new Date().toISOString() });
        }
      })
      .catch(() => {
        if (cancelled) return;
        const s = localStorage.getItem(summaryStorageKey(incidentId)) || prefilledSummary || "";
        setSummary(s);
        setSavedSummary(s);
      })
      .finally(() => { if (!cancelled) setLoading(false); });
    return () => { cancelled = true; };
  }, [incidentId, prefilledSummary]);

  // Sync when parent pushes a new summary (user saved on Summary tab while RCA tab was mounted)
  useEffect(() => {
    if (prefilledSummary && !isLocked) {
      setSummary(prefilledSummary);
      setSavedSummary(prefilledSummary);
    }
  // Only run when prefilledSummary changes; isLocked guards an already-approved RCA
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [prefilledSummary]);

  // Save Draft → DB
  const handleSave = useCallback(async () => {
    setSaving(true); setSaveErr(null);
    try {
      await updateOrApproveRCA(incidentId, { content: { summary, description: "" } });
      setSavedSummary(summary);
      setIsEditing(false);
    } catch {
      setSaveErr("Could not save to server. Please try again.");
    } finally { setSaving(false); }
  }, [incidentId, summary]);

  // Cancel
  const handleCancel = useCallback(() => {
    setSummary(savedSummary);
    setIsEditing(false);
    setSaveErr(null);
  }, [savedSummary]);

  // Finalise RCA — optimistic lock, but revert + surface error if the server rejects
  const handleFinalise = useCallback(async () => {
    setApproving(true); setSaveErr(null);
    const prev = { status, approval, savedSummary, isEditing };
    const now = new Date().toISOString();
    setSavedSummary(summary);
    setStatus("approved");
    setIsEditing(false);
    setApproval({ name: approverName, approvedAt: now });
    try {
      await updateOrApproveRCA(incidentId, { content: { summary, description: "" } });
      const updated = await updateOrApproveRCA(incidentId, { approved: true });
      // Trust the server's recorded approver/time when present
      if (updated.approved_by) {
        setApproval({ name: updated.approved_by, approvedAt: updated.approved_at ?? now });
      }
    } catch {
      // Roll back the optimistic approval — the DB is NOT approved
      setStatus(prev.status);
      setApproval(prev.approval);
      setSavedSummary(prev.savedSummary);
      setIsEditing(prev.isEditing);
      setSaveErr("Could not finalise the RCA on the server. Nothing was approved — please try again.");
    } finally { setApproving(false); }
  }, [incidentId, summary, approverName, status, approval, savedSummary, isEditing]);

  // ⌘S
  useEffect(() => {
    const h = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === "s" && isEditing) {
        e.preventDefault(); handleSave();
      }
    };
    window.addEventListener("keydown", h);
    return () => window.removeEventListener("keydown", h);
  }, [isEditing, handleSave]);

  if (loading) {
    return (
      <div className="document-tab rca-tab-root">
        <div className="rca-tab-loading">
          <div className="loading-spinner" />
          <span className="muted-text">Loading RCA…</span>
        </div>
      </div>
    );
  }

  return (
    <div className="document-tab rca-tab-root">

      {/* Header */}
      <div className="rca-tab-header-clean">
        <h2 className="rca-tab-title">Root Cause Analysis</h2>
        <div className="rca-tab-meta">
          {displayId     && <span className="rca-display-id">{displayId}</span>}
          {sev           && <span className={`badge ${sevClass}`}>{sev}</span>}
          {incidentTitle && <span className="muted-text rca-inc-title">{incidentTitle}</span>}
          <StatusChip status={status} />
        </div>
      </div>

      {/* Error */}
      {saveErr && (
        <div className="rca-err-banner" role="alert">
          <span>⚠ {saveErr}</span>
          <button type="button" className="rca-err-close" onClick={() => setSaveErr(null)}>×</button>
        </div>
      )}

      <div className="rca-tab-body">

        {/* ── RCA Summary — big card ─────────────────────────────────── */}
        <div className="rca-field-card">
          <div className="rca-field-header">
            <div>
              <h3 className="rca-field-title">RCA Summary</h3>
              <p className="rca-field-sub">From the incident summary — edit as needed before finalising.</p>
            </div>
            <div className="rca-field-header-actions">
              {!isEditing && !isLocked && (
                <button className="rca-edit-icon-btn" type="button"
                  onClick={() => { setIsEditing(true); setTimeout(() => textareaRef.current?.focus(), 40); }}>
                  ✎ Edit
                </button>
              )}
              {!isEditing && summary && (
                <button className="rca-copy-btn" type="button"
                  onClick={() => navigator.clipboard?.writeText(summary).catch(() => {})} title="Copy">⧉</button>
              )}
            </div>
          </div>

          {isEditing ? (
            <textarea
              ref={textareaRef}
              className="document-tab-editor rca-editor-main"
              placeholder="Edit the RCA summary here…"
              value={summary}
              onChange={(e) => setSummary(e.target.value)}
            />
          ) : (
            <div className="rca-field-content">
              {summary || <span className="muted-text">—</span>}
            </div>
          )}

          {isEditing && (
            <div className="rca-editor-actions">
              <button className="topbar-button" type="button"
                disabled={saving} onClick={handleCancel}>
                Cancel
              </button>
              <button className="topbar-button primary" type="button"
                disabled={saving || !isDirty} onClick={handleSave}>
                {saving ? "Saving…" : "Save Draft  ⌘S"}
              </button>
            </div>
          )}
        </div>

        {/* ── Approve & Finalise sidebar ─────────────────────────────── */}
        <div className="rca-tab-sidebar">
          <div className="rca-sidebar-card">
            <h3 className="rca-sidebar-title">Approve &amp; Finalise</h3>

            <button
              className="topbar-button primary rca-finalise-btn"
              type="button"
              disabled={approving || isLocked}
              onClick={handleFinalise}
            >
              {approving ? "Finalising…" : "Finalise RCA"}
            </button>

            {isLocked && approval && (
              <div className="rca-approved-line">
                <span className="rca-approved-check">✓</span>
                <span>
                  <strong>{approval.name}</strong> approved the RCA
                  <span className="rca-approved-time"> · {timeAgo(approval.approvedAt)}</span>
                </span>
              </div>
            )}
          </div>
        </div>

      </div>
    </div>
  );
}
