import { useEffect, useRef, useState, useCallback } from "react";
import { Incident } from "../../types/incident";
import { updateOrApproveRCA } from "../../api/endpoints/rca";

// ── Storage key — shared with RCATab for summary hand-off ─────────────────────
export function summaryStorageKey(incidentId: string) {
  return `im_summary_${incidentId}`;
}

// ── Live ticker ───────────────────────────────────────────────────────────────
function useLiveTicker(fromIso: string | undefined) {
  const [elapsed, setElapsed] = useState(0);
  useEffect(() => {
    if (!fromIso) return;
    const tick = () => setElapsed(Math.floor((Date.now() - new Date(fromIso).getTime()) / 1000));
    tick();
    const id = setInterval(tick, 1000);
    return () => clearInterval(id);
  }, [fromIso]);
  return elapsed;
}

function formatDuration(secs: number): string {
  if (secs < 60) return `${secs}s`;
  if (secs < 3600) { const m = Math.floor(secs / 60), s = secs % 60; return s === 0 ? `${m}m` : `${m}m ${s}s`; }
  const h = Math.floor(secs / 3600), m = Math.floor((secs % 3600) / 60);
  return m === 0 ? `${h}h` : `${h}h ${m}m`;
}

function formatElapsed(secs: number): string {
  if (secs < 60) return `${secs}s ago`;
  if (secs < 3600) return `${Math.floor(secs / 60)}m ago`;
  const h = Math.floor(secs / 3600), m = Math.floor((secs % 3600) / 60);
  return m === 0 ? `${h}h ago` : `${h}h ${m}m ago`;
}

const REFRESH_INTERVAL = 15 * 60;

// ── Latest version badge ──────────────────────────────────────────────────────
function LatestVersionBadge({ savedAgeSecs, onRefresh }: { savedAgeSecs: number; onRefresh: () => void }) {
  if (savedAgeSecs === 0) return null;
  const isDue = savedAgeSecs >= REFRESH_INTERVAL;
  return (
    <div className={`sum-version-badge${isDue ? " due" : ""}`}>
      {isDue ? (
        <>
          <span className="sum-version-icon">🔄</span>
          <span>Summary update due</span>
          <button className="sum-refresh-btn" type="button" onClick={onRefresh}>Update now</button>
        </>
      ) : (
        <>
          <span className="sum-version-icon sum-version-ok">✓</span>
          <span>Local draft</span>
          <span className="sum-version-sep">·</span>
          <span>saved {formatElapsed(savedAgeSecs)}</span>
          <span className="sum-version-sep">·</span>
          <span className="sum-version-next">carries to RCA · update due in {formatDuration(REFRESH_INTERVAL - savedAgeSecs)}</span>
        </>
      )}
    </div>
  );
}

// ── Props ─────────────────────────────────────────────────────────────────────
type Props = {
  incident: Incident | null;
  bridgeStartedAt?: string;
  onSummarySaved?: (text: string) => void;
};

export default function SummaryTab({ incident, bridgeStartedAt, onSummarySaved }: Props) {
  const stateAge     = useLiveTicker(bridgeStartedAt);
  const [summaryText, setSummaryText] = useState("");
  const [savedText,   setSavedText]   = useState("");
  const [lastSavedAt, setLastSavedAt] = useState<string | undefined>(undefined);
  const [saving,      setSaving]      = useState(false);
  const [saveErr,     setSaveErr]     = useState<string | null>(null);
  const lastSavedAge = useLiveTicker(lastSavedAt);
  const isDirty      = summaryText !== savedText;
  const textareaRef  = useRef<HTMLTextAreaElement>(null);

  const incidentId = incident?.id ?? "";

  // Load persisted summary on mount
  useEffect(() => {
    if (!incidentId) return;
    const stored = localStorage.getItem(summaryStorageKey(incidentId));
    if (stored) { setSummaryText(stored); setSavedText(stored); }
  }, [incidentId]);

  const handleSave = useCallback(async () => {
    setSaving(true);
    setSaveErr(null);
    if (incidentId) localStorage.setItem(summaryStorageKey(incidentId), summaryText);
    try {
      await updateOrApproveRCA(incidentId, { content: { summary: summaryText, description: "" } });
    } catch {
      setSaveErr("Could not save to server. Changes are stored locally.");
    }
    setSavedText(summaryText);
    setLastSavedAt(new Date().toISOString());
    setSaving(false);
    onSummarySaved?.(summaryText);
  }, [summaryText, incidentId, onSummarySaved]);

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === "s") { e.preventDefault(); if (isDirty) handleSave(); }
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [isDirty, handleSave]);

  if (!incident) {
    return (
      <div className="document-tab">
        <div className="document-tab-empty"><p className="muted-text">Loading…</p></div>
      </div>
    );
  }

  const sev = String(incident.severity);
  const sevClass = sev === "SEV1" || sev === "P1" ? "red" : sev === "SEV2" || sev === "P2" ? "orange" : "blue";
  return (
    <div className="document-tab sum-root">

      {/* ── Live header strip ─────────────────────────────────────────── */}
      <div className="sum-header-strip">
        <div className="sum-header-item">
          <span className="sum-header-label">Bridge active for</span>
          <span className="sum-header-value sum-clock">
            {bridgeStartedAt ? formatDuration(stateAge) : "—"}
          </span>
        </div>
        <div className="sum-header-divider" />
        <div className="sum-header-item">
          <span className="sum-header-label">Severity</span>
          <span className={`sum-sev-chip sum-sev-${sevClass}`}>{incident.severity}</span>
        </div>
        <div className="sum-header-divider" />
        <div className="sum-header-item">
          <span className="sum-header-label">Draft saved</span>
          <span className={`sum-updated-chip${lastSavedAt ? "" : " sum-never"}`}>
            {lastSavedAt
              ? <><span className="sum-pulse-dot" />{formatElapsed(lastSavedAge)}</>
              : "not saved yet"}
          </span>
        </div>
      </div>

      {/* ── Save error ────────────────────────────────────────────────── */}
      {saveErr && (
        <div className="rca-err-banner" role="alert">
          <span>⚠ {saveErr}</span>
          <button type="button" className="rca-err-close" onClick={() => setSaveErr(null)}>×</button>
        </div>
      )}

      {/* ── Summary editor ────────────────────────────────────────────── */}
      <div className="sum-card">
        <div className="sum-card-header">
          <div>
            <h3 className="sum-card-title">Live Summary</h3>
            <p className="sum-card-sub">What is happening right now</p>
          </div>
          <span className={`sum-live-chip${lastSavedAt ? "" : " sum-never"}`}>
            {lastSavedAt
              ? <><span className="sum-pulse-dot" />Updated {formatElapsed(lastSavedAge)}</>
              : "Not updated yet"}
          </span>
        </div>

        <textarea
          ref={textareaRef}
          className="document-tab-editor sum-editor-large"
          placeholder="What is happening right now? (not synced with the backend yet)"
          value={summaryText}
          onChange={(e) => setSummaryText(e.target.value)}
        />

        <LatestVersionBadge
          savedAgeSecs={lastSavedAt ? lastSavedAge : 0}
          onRefresh={() => textareaRef.current?.focus()}
        />

        {savedText && isDirty && (
          <div className="sum-last-saved">
            <span>🕐 Draft saved {formatElapsed(lastSavedAge)}</span>
            <button className="sum-discard-btn" type="button" onClick={() => setSummaryText(savedText)}>
              Discard changes
            </button>
          </div>
        )}

        <div className="sum-save-footer">
          {isDirty && <span className="sum-unsaved-badge">Unsaved</span>}
          <button className="topbar-button primary" type="button"
            disabled={!isDirty || saving} onClick={handleSave}>
            {saving ? "Saving…" : "Save  ⌘S"}
          </button>
        </div>
      </div>
    </div>
  );
}
