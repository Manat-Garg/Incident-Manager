import { useState, useCallback, useMemo, type CSSProperties } from "react";
import { LifecycleTimestamps } from "../../utils/lifecycle";
import { buildLifecycleStages } from "../../utils/workflow";
import { formatDuration } from "../../../../utils/duration";
import { WorkflowConfig } from "../../../../types/workflow";
import { Incident } from "../../../../types/incident";
import type { OperationalMetadata } from "../../hooks/useIncidentDetail";
import EditableSectionShell from "../../../../components/shared/EditableSectionShell";
import LifecycleTimelineItem from "../lifecycle/LifecycleTimelineItem";
import LifecycleMetricsDisplay from "../lifecycle/LifecycleMetrics";
import { useCan } from "../../../../rbac/hooks";
import { INCIDENT_UPDATE, INCIDENT_TRANSITION } from "../../../../rbac/permissions";

type IncidentLifecyclePanelProps = {
  incident: Incident | null;
  lifecycleTimestamps: LifecycleTimestamps | null;
  derivedMetrics: import("../../utils/lifecycle").LifecycleMetric[] | null;
  workflowConfig?: WorkflowConfig;
  onUpdateTimestamp: (key: string, timestamp: string | null) => void;
  onOpenStatusModal?: () => void;
  mttd?: string;
  onUpdateMetadata?: (patch: Partial<OperationalMetadata>) => Promise<void>;
  loading?: boolean;
};

type LifecycleTone = "red" | "orange" | "yellow" | "lime" | "green";

function computeDurationFromPrev(
  stages: Array<{ key: string; timestamp: string | null }>,
  currentIndex: number
): string | null {
  if (currentIndex === 0) return null;
  const prev = stages[currentIndex - 1].timestamp;
  const curr = stages[currentIndex].timestamp;
  if (!prev || !curr) return null;
  const diff = new Date(curr).getTime() - new Date(prev).getTime();
  if (diff < 0) return null;
  return formatDuration(diff);
}

function getLifecycleTone(stateKey: string, index: number, total: number): LifecycleTone {
  const normalized = stateKey.toLowerCase();
  if (normalized.includes("investigating")) return "red";
  if (normalized.includes("mitigating") || normalized.includes("mitigated")) return "orange";
  if (normalized.includes("resolved")) return "lime";
  if (normalized.includes("closed")) return "green";

  const progress = total <= 1 ? 0 : index / (total - 1);
  if (progress <= 0.25) return "red";
  if (progress <= 0.5) return "orange";
  if (progress <= 0.75) return "yellow";
  return "green";
}

export default function IncidentLifecyclePanel({
  incident,
  lifecycleTimestamps,
  derivedMetrics,
  workflowConfig,
  onUpdateTimestamp,
  onOpenStatusModal,
  mttd = "",
  onUpdateMetadata,
  loading = false,
}: IncidentLifecyclePanelProps) {
  const canEdit = useCan(INCIDENT_UPDATE);
  const canTransition = useCan(INCIDENT_TRANSITION);
  const [isEditing, setIsEditing] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [draft, setDraft] = useState<Record<string, string>>({});
  const [mttdDraft, setMttdDraft] = useState("");

  const stages = useMemo(
    () => (lifecycleTimestamps ? buildLifecycleStages(lifecycleTimestamps, workflowConfig) : []),
    [lifecycleTimestamps, workflowConfig]
  );

  const pendingStates = useMemo(() => {
    const set = new Set<string>();
    for (const stage of stages) {
      if (!stage.timestamp) {
        set.add(stage.key);
      }
    }
    return set;
  }, [stages]);

  const totalStages = stages.length;
  const currentState = incident?.state ?? "";
  const configuredCurrentIndex = stages.findIndex((stage) => stage.key === currentState);
  const lastRecordedIndex = stages.reduce(
    (lastIndex, stage, index) => (stage.timestamp ? index : lastIndex),
    -1
  );
  const currentIndex = configuredCurrentIndex >= 0 ? configuredCurrentIndex : lastRecordedIndex;
  const activeStageIndex = currentIndex >= 0 ? currentIndex : 0;
  const activeBoundaryIndex = Math.min(activeStageIndex + 1, totalStages);
  const nonEditableStates = useMemo(() => {
    const set = new Set<string>();
    stages.forEach((stage, index) => {
      const isFuture = currentIndex >= 0 ? index > currentIndex : !stage.timestamp;
      const isCurrentMissingTiming = index === currentIndex && pendingStates.has(stage.key);
      if (isFuture || isCurrentMissingTiming) {
        set.add(stage.key);
      }
    });
    return set;
  }, [currentIndex, pendingStates, stages]);

  const hasChanges = useMemo(() => {
    if (mttdDraft !== mttd) return true;
    if (!lifecycleTimestamps) return false;
    return Object.entries(draft).some(([key, val]) => {
      if (nonEditableStates.has(key)) return false;
      return val !== lifecycleTimestamps[key];
    });
  }, [draft, lifecycleTimestamps, nonEditableStates, mttdDraft, mttd]);

  const enterEdit = useCallback(() => {
    const initialDraft: Record<string, string> = {};
    if (lifecycleTimestamps) {
      for (const [k, v] of Object.entries(lifecycleTimestamps)) {
        if (v) {
          // Convert RFC3339 to datetime-local compatible format (strip timezone)
          const localFormat = v.replace(/\.\d+Z$/, "").replace("Z", "");
          initialDraft[k] = localFormat;
        }
      }
    }
    setDraft(initialDraft);
    setMttdDraft(mttd);
    setIsEditing(true);
  }, [lifecycleTimestamps, mttd]);

  const handleCancel = useCallback(() => {
    setIsEditing(false);
    setDraft({});
    setMttdDraft(mttd);
  }, [mttd]);

  const handleSave = useCallback(async () => {
    setIsSaving(true);
    try {
      if (lifecycleTimestamps) {
        for (const stage of stages) {
          const key = stage.key;
          if (nonEditableStates.has(key)) continue;
          const newVal = draft[key];
          const oldVal = lifecycleTimestamps[key];
          if (newVal !== undefined && newVal !== oldVal) {
            await onUpdateTimestamp(key, newVal || null);
          }
        }
      }
      // MTTD is a manual value persisted to incident metadata.
      if (mttdDraft !== mttd && onUpdateMetadata) {
        await onUpdateMetadata({ mttd: mttdDraft });
      }
      setIsEditing(false);
      setDraft({});
    } finally {
      setIsSaving(false);
    }
  }, [draft, lifecycleTimestamps, stages, onUpdateTimestamp, nonEditableStates, mttdDraft, mttd, onUpdateMetadata]);

  const updateDraft = useCallback((key: string, value: string) => {
    setDraft((prev) => ({ ...prev, [key]: value }));
  }, []);

  const lifecycleGridStyle = {
    "--lifecycle-stage-count": Math.max(totalStages, 1),
    "--lifecycle-track-min-width": `${Math.max(totalStages, 1) * 180 + Math.max(totalStages - 1, 0) * 12}px`,
  } as CSSProperties;
  const lifecycleDotBoundaries = Array.from(
    new Set([0, activeBoundaryIndex, totalStages])
  ).sort((a, b) => a - b);

  return (
    <EditableSectionShell
      title="Incident Lifecycle"
      isEditing={isEditing}
      isSaving={isSaving}
      hasChanges={hasChanges}
      onEdit={canEdit ? enterEdit : undefined}
      onSave={handleSave}
      onCancel={handleCancel}
      className="lifecycle-panel"
    >
      {loading && !lifecycleTimestamps ? (
        <div className="muted-text section-empty-state">
          Loading lifecycle data...
        </div>
      ) : workflowConfig?.states.length === 0 ? (
        <div className="muted-text section-empty-state">
          Workflow configuration unavailable.
        </div>
      ) : (
        <>
          {canTransition && onOpenStatusModal && (
            <div className="lifecycle-status-action-row">
              <button
                type="button"
                className="topbar-button"
                onClick={onOpenStatusModal}
              >
                Change Status
              </button>
            </div>
          )}
          <div className="lifecycle-progress-tracker" style={lifecycleGridStyle} aria-hidden="true">
            <div className="lifecycle-progress-track-inner">
              <div className="lifecycle-progress-segments">
                {stages.map((stage, index) => {
                  const tone = getLifecycleTone(stage.key, index, totalStages);
                  const isProgressed = index <= activeStageIndex;

                  return (
                    <div
                      key={`${stage.key}-segment`}
                      className={`lifecycle-progress-segment lifecycle-progress-segment-${tone} ${
                        isProgressed ? "progressed" : "pending"
                      }`}
                    />
                  );
                })}
              </div>
              <div className="lifecycle-progress-dots">
                {lifecycleDotBoundaries.map((boundaryIndex) => {
                  const toneIndex = Math.max(Math.min(boundaryIndex - 1, totalStages - 1), 0);
                  const tone = getLifecycleTone(stages[toneIndex]?.key ?? "", toneIndex, totalStages);
                  const isProgressed = boundaryIndex <= activeBoundaryIndex;
                  const isCurrent = boundaryIndex === activeBoundaryIndex;
                  const boundaryStyle = {
                    "--lifecycle-boundary-position": `${totalStages > 0 ? (boundaryIndex / totalStages) * 100 : 0}%`,
                  } as CSSProperties;

                  return (
                    <span
                      key={`boundary-${boundaryIndex}`}
                      style={boundaryStyle}
                      className={`lifecycle-progress-dot lifecycle-progress-dot-${tone} ${
                        isProgressed ? "progressed" : "pending"
                      } ${isCurrent ? "current" : ""}`}
                    />
                  );
                })}
              </div>
            </div>
          </div>

          <div className="lifecycle-cards-grid" style={lifecycleGridStyle}>
            {stages.map((stage, index) => {
              const key = stage.key;
              const isFuture = currentIndex >= 0 ? index > currentIndex : !stage.timestamp;
              const isCurrent = index === activeStageIndex;
              const isTimingEditable = !nonEditableStates.has(key);
              const editValue = isEditing
                ? (draft[key] ?? lifecycleTimestamps?.[key] ?? "")
                : "";

              return (
                <LifecycleTimelineItem
                  key={stage.key}
                  stage={stage}
                  tone={getLifecycleTone(stage.key, index, totalStages)}
                  durationFromPrev={computeDurationFromPrev(stages, index)}
                  isEditing={isEditing}
                  editValue={editValue ?? ""}
                  isFuture={isFuture}
                  isCurrent={isCurrent}
                  isTimingEditable={isTimingEditable}
                  onEditChange={(value) => {
                    updateDraft(key, value);
                  }}
                />
              );
            })}
          </div>

          <LifecycleMetricsDisplay
            metrics={derivedMetrics}
            mttd={isEditing ? mttdDraft : mttd}
            isEditing={isEditing}
            onMttdChange={setMttdDraft}
          />
        </>
      )}
    </EditableSectionShell>
  );
}
