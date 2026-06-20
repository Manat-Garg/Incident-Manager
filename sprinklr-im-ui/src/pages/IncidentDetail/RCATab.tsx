import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { getRCA, updateRCA, approveRCA } from "../../api/endpoints/rca";
import { useAuth } from "../../rbac/hooks";
import { useToast } from "../../hooks/useToast";
import { useApprovalChain } from "../../features/incident-detail/hooks/useApprovalChain";
import RCAConfirmationModal from "../../features/incident-detail/components/modals/RCAConfirmationModal";

function timeAgo(iso: string): string {
  const secs = Math.floor((Date.now() - new Date(iso).getTime()) / 1000);
  if (secs < 60) return `${secs}s ago`;
  if (secs < 3600) return `${Math.floor(secs / 60)}m ago`;
  return `${Math.floor(secs / 3600)}h ago`;
}

type Approval = { name: string; approvedAt: string };

type Props = {
  incidentId: string;
  displayId?: string;
  incidentTitle?: string;
  severity?: string | number;
  incidentState?: string;
  onCloseIncident?: () => Promise<void>;
};

function StatusChip({ status }: { status: string }) {
  const map: Record<string, { label: string; cls: string }> = {
    draft: { label: "Draft", cls: "rca-status-draft" },
    approved: { label: "Approved", cls: "rca-status-approved" },
  };
  const s = map[status.toLowerCase()] ?? map.draft;
  return <span className={`rca-tab-status ${s.cls}`}>{s.label}</span>;
}

export default function RCATab({ incidentId, displayId, incidentTitle, severity, incidentState, onCloseIncident }: Props) {
  const { user } = useAuth();
  const { addToast } = useToast();
  const approverName = user?.email ?? "You";

  const { chain, approveLevel: approveChainLevel } = useApprovalChain(
    incidentId,
    (msg) => addToast(msg, "error"),
  );

  // Level-aware approval state derived from the chain.
  const hasLevels = chain.levels.length > 0;
  const pendingLevel = chain.pendingLevel;
  const isHighestPending = hasLevels && pendingLevel === chain.highestLevel;
  const isPendingLevelOwner = useMemo(() => {
    if (!hasLevels || pendingLevel === 0) return false;
    const lvl = chain.levels.find((l) => l.level === pendingLevel);
    if (!lvl) return false;
    const email = (user?.email ?? "").toLowerCase();
    const id = user?.id ?? "";
    return (lvl.owners ?? []).some(
      (o) => (email && o.email.toLowerCase() === email) || (id && o.userId === id),
    );
  }, [hasLevels, pendingLevel, chain.levels, user]);

  const [summary, setSummary] = useState("");
  const [savedSummary, setSavedSummary] = useState("");
  const [isEditing, setIsEditing] = useState(false);
  const [saving, setSaving] = useState(false);
  const [saveErr, setSaveErr] = useState<string | null>(null);
  const [status, setStatus] = useState("draft");
  const [approval, setApproval] = useState<Approval | null>(null);
  const [approving, setApproving] = useState(false);
  const [showApprovalModal, setShowApprovalModal] = useState(false);
  const [loading, setLoading] = useState(true);
  const [loadErr, setLoadErr] = useState<string | null>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const isLocked = status === "approved";
  const isDirty = summary !== savedSummary;
  const sev = String(severity ?? "");
  const sevClass = sev === "SEV0" || sev === "P0" ? "red" : sev === "SEV1" || sev === "P1" ? "orange" : "blue";

  // Load RCA from backend
  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setLoadErr(null);
    getRCA(incidentId)
      .then((data) => {
        if (cancelled) return;
        const s = data.content?.summary ?? "";
        setSummary(s);
        setSavedSummary(s);
        setStatus(data.status ?? "draft");
        if (data.approved_by || data.approved_by_name) {
          setApproval({
            name: data.approved_by_name || data.approved_by || "",
            approvedAt: data.approved_at ?? new Date().toISOString(),
          });
        }
      })
      .catch((err) => {
        if (cancelled) return;
        setLoadErr("Failed to load RCA.");
        console.error("RCA load error:", err);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [incidentId]);

  // Save Draft
  const handleSave = useCallback(async () => {
    setSaving(true);
    setSaveErr(null);
    try {
      await updateRCA(incidentId, { content: { summary, description: "" } });
      setSavedSummary(summary);
      setIsEditing(false);
      addToast("RCA draft saved.", "success");
    } catch (err) {
      setSaveErr("Could not save to server. Please try again.");
      addToast("Failed to save RCA draft.", "error");
      console.error("RCA save error:", err);
    } finally {
      setSaving(false);
    }
  }, [incidentId, summary, addToast]);

  // Cancel
  const handleCancel = useCallback(() => {
    setSummary(savedSummary);
    setIsEditing(false);
    setSaveErr(null);
  }, [savedSummary]);

  const requestFinalise = useCallback(() => {
    if (!summary.trim()) {
      setSaveErr("RCA content cannot be empty before finalising.");
      addToast("RCA content cannot be empty before finalising.", "error");
      return;
    }
    setShowApprovalModal(true);
  }, [summary, addToast]);

  // Finalise / approve. With a hierarchical chain this approves the current
  // pending level; the legacy flat approve is used only when no levels exist.
  const handleFinalise = useCallback(async () => {
    setApproving(true);
    setSaveErr(null);
    try {
      // Save content first (also flags edited_pending mid-chain on the backend).
      await updateRCA(incidentId, { content: { summary, description: "" } });

      if (hasLevels) {
        // Highest level = final authority. Approving it must also close the
        // incident (Option A): require the incident to be Resolved first.
        if (isHighestPending) {
          const state = (incidentState ?? "").toLowerCase();
          if (state !== "resolved") {
            const msg = "Move the incident to Resolved before final approval.";
            setSaveErr(msg);
            addToast(msg, "error");
            setShowApprovalModal(false);
            return;
          }
        }

        const fresh = await approveChainLevel(pendingLevel);
        setSavedSummary(summary);
        setIsEditing(false);
        setShowApprovalModal(false);
        // Status becomes "approved" only when the highest level is approved.
        if (fresh?.highestApproved) {
          setStatus("approved");
          const top = fresh.levels.find((l) => l.level === fresh.highestLevel);
          setApproval({
            name: top?.approvedByName || top?.approvedBy || approverName,
            approvedAt: top?.approvedAt ?? new Date().toISOString(),
          });
          // Final approval closes the incident, which posts the Final RCA comment.
          if (onCloseIncident) {
            await onCloseIncident();
            addToast("RCA finalised — incident closed. Final RCA posted to Jira.", "success");
          } else {
            addToast("Final level approved — RCA is finalised.", "success");
          }
        } else {
          addToast(`Level ${pendingLevel} approved.`, "success");
        }
      } else {
        const updated = await approveRCA(incidentId);
        setSavedSummary(summary);
        setStatus("approved");
        setIsEditing(false);
        setShowApprovalModal(false);
        setApproval({
          name: updated.approved_by_name || updated.approved_by || approverName,
          approvedAt: updated.approved_at ?? new Date().toISOString(),
        });
        addToast("RCA finalised and approved.", "success");
      }
    } catch (err) {
      const message = err instanceof Error && err.message ? err.message : "Could not finalise the RCA on the server. Please try again.";
      setSaveErr(message);
      addToast(message, "error");
      console.error("RCA finalise error:", err);
    } finally {
      setApproving(false);
    }
  }, [incidentId, summary, approverName, addToast, hasLevels, pendingLevel, isHighestPending, incidentState, onCloseIncident, approveChainLevel]);

  // Handle editing after approval — reset to draft
  const handleEditAfterApproval = useCallback(() => {
    setStatus("draft");
    setIsEditing(true);
    setTimeout(() => textareaRef.current?.focus(), 40);
  }, []);

  // Keyboard shortcut
  useEffect(() => {
    const h = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === "s" && isEditing) {
        e.preventDefault();
        handleSave();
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

  if (loadErr) {
    return (
      <div className="document-tab rca-tab-root">
        <div className="rca-tab-loading">
          <span className="muted-text">{loadErr}</span>
          <button className="topbar-button" type="button" onClick={() => window.location.reload()}>
            Retry
          </button>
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
          {displayId && <span className="rca-display-id">{displayId}</span>}
          {sev && <span className={`badge ${sevClass}`}>{sev}</span>}
          {incidentTitle && <span className="muted-text rca-inc-title">{incidentTitle}</span>}
          <StatusChip status={status} />
        </div>
      </div>

      {/* Error */}
      {saveErr && (
        <div className="rca-err-banner" role="alert">
          <span>{saveErr}</span>
          <button type="button" className="rca-err-close" onClick={() => setSaveErr(null)}>
            ×
          </button>
        </div>
      )}

      <div className="rca-tab-body">
        {/* ── RCA Summary — big card ─────────────────────────────────── */}
        <div className="rca-field-card">
          <div className="rca-field-header">
            <div>
              <h3 className="rca-field-title">RCA Summary</h3>
              <p className="rca-field-sub">
                {isLocked
                  ? "This RCA has been approved and finalised."
                  : "Edit the RCA summary before finalising."}
              </p>
            </div>
            <div className="rca-field-header-actions">
              {!isEditing && !isLocked && (
                <button
                  className="rca-edit-icon-btn"
                  type="button"
                  onClick={() => {
                    setIsEditing(true);
                    setTimeout(() => textareaRef.current?.focus(), 40);
                  }}
                >
                  ✎ Edit
                </button>
              )}
              {!isEditing && isLocked && (
                <button
                  className="rca-edit-icon-btn"
                  type="button"
                  onClick={handleEditAfterApproval}
                >
                  ✎ Edit (resets to draft)
                </button>
              )}
              {!isEditing && summary && (
                <button
                  className="rca-copy-btn"
                  type="button"
                  onClick={() => navigator.clipboard?.writeText(summary).catch(() => { })}
                  title="Copy"
                >
                  ⧉
                </button>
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
              {summary || <span className="muted-text">No RCA summary yet.</span>}
            </div>
          )}

          {isEditing && (
            <div className="rca-editor-actions">
              <button className="topbar-button" type="button" disabled={saving} onClick={handleCancel}>
                Cancel
              </button>
              <button
                className="topbar-button primary"
                type="button"
                disabled={saving || !isDirty}
                onClick={handleSave}
              >
                {saving ? "Saving…" : "Save Draft ⌘S"}
              </button>
            </div>
          )}
        </div>

        {/* ── Approve & Finalise sidebar ─────────────────────────────── */}
        <div className="rca-tab-sidebar">
          <div className="rca-sidebar-card">
            <h3 className="rca-sidebar-title">Approve &amp; Finalise</h3>

            {(() => {
              // No levels → legacy single finalise.
              if (!hasLevels) {
                return (
                  <button
                    className="topbar-button primary rca-finalise-btn"
                    type="button"
                    disabled={approving || isLocked}
                    onClick={requestFinalise}
                  >
                    {approving ? "Finalising…" : "Finalise RCA"}
                  </button>
                );
              }
              // Fully approved.
              if (chain.highestApproved) {
                return <p className="muted-text">All levels approved — RCA finalised.</p>;
              }
              // It's this owner's turn at the pending level.
              if (isPendingLevelOwner) {
                return (
                  <button
                    className="topbar-button primary rca-finalise-btn"
                    type="button"
                    disabled={approving}
                    onClick={requestFinalise}
                  >
                    {approving
                      ? "Approving…"
                      : isHighestPending
                        ? "Approve & Close Incident"
                        : `Approve Level ${pendingLevel}`}
                  </button>
                );
              }
              // Not this user's turn.
              return (
                <p className="muted-text">
                  {pendingLevel > 0
                    ? `Awaiting approval from Level ${pendingLevel} owner(s).`
                    : "No approval level is pending."}
                </p>
              );
            })()}

            {isLocked && approval && !hasLevels && (
              <div className="rca-approved-line">
                <span className="rca-approved-check">✓</span>
                <span>
                  <strong>{approval.name}</strong> approved the RCA
                  <span className="rca-approved-time"> · {timeAgo(approval.approvedAt)}</span>
                </span>
              </div>
            )}
          </div>

          {/* ── Approval progress — who approved each level ────────────── */}
          {hasLevels && (
            <div className="rca-sidebar-card">
              <h3 className="rca-sidebar-title">Approval Progress</h3>
              <ul className="rca-approval-progress">
                {chain.levels.map((lvl) => {
                  const isFinal = lvl.level === chain.highestLevel;
                  return (
                    <li
                      key={lvl.level}
                      className={`rca-approval-step ${lvl.approved ? "approved" : lvl.level === pendingLevel ? "pending" : "locked"}`}
                    >
                      <span className="rca-approval-step-level">
                        Level {lvl.level}
                        {isFinal && <span className="rca-approval-final"> · Final</span>}
                      </span>
                      {lvl.approved ? (
                        <span className="rca-approval-step-by">
                          ✓ {lvl.approvedByName || lvl.approvedBy}
                          {lvl.approvedAt && (
                            <span className="rca-approved-time"> · {timeAgo(lvl.approvedAt)}</span>
                          )}
                        </span>
                      ) : lvl.level === pendingLevel ? (
                        <span className="rca-approval-step-state pending">Awaiting approval</span>
                      ) : (
                        <span className="rca-approval-step-state locked">Pending lower levels</span>
                      )}
                    </li>
                  );
                })}
              </ul>
            </div>
          )}
        </div>
      </div>

      {showApprovalModal ? (
        <RCAConfirmationModal
          incidentTitle={incidentTitle}
          isSubmitting={approving}
          onConfirm={handleFinalise}
          onCancel={() => {
            if (!approving) setShowApprovalModal(false);
          }}
        />
      ) : null}
    </div>
  );
}
