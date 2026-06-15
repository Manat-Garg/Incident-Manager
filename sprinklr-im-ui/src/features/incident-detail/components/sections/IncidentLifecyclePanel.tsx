import { useState, useCallback, useMemo } from "react";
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

  const hasChanges = useMemo(() => {
    if (mttdDraft !== mttd) return true;
    if (!lifecycleTimestamps) return false;
    return Object.entries(draft).some(([key, val]) => {
      if (pendingStates.has(key)) return false;
      return val !== lifecycleTimestamps[key];
    });
  }, [draft, lifecycleTimestamps, pendingStates, mttdDraft, mttd]);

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
          if (pendingStates.has(key)) continue;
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
  }, [draft, lifecycleTimestamps, stages, onUpdateTimestamp, pendingStates, mttdDraft, mttd, onUpdateMetadata]);

  const updateDraft = useCallback((key: string, value: string) => {
    setDraft((prev) => ({ ...prev, [key]: value }));
  }, []);

  const totalStages = stages.length;
  const currentState = incident?.state ?? "";

  return (
    <EditableSectionShell
      title="Incident Lifecycle"
      count={stages.filter((s) => s.timestamp).length}
      isEditing={isEditing}
      isSaving={isSaving}
      hasChanges={hasChanges}
      onEdit={canEdit ? enterEdit : undefined}
      onSave={handleSave}
      onCancel={handleCancel}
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
          <div className="lifecycle-timeline">
            {stages.map((stage, index) => {
              const key = stage.key;
              const isPending = pendingStates.has(key);
              const isCurrent = key === currentState;
              const editValue = isEditing
                ? (draft[key] ?? lifecycleTimestamps?.[key] ?? "")
                : "";

              return (
                <LifecycleTimelineItem
                  key={stage.key}
                  stage={stage}
                  index={index}
                  total={totalStages}
                  durationFromPrev={computeDurationFromPrev(stages, index)}
                  isEditing={isEditing}
                  isLast={index === totalStages - 1}
                  editValue={editValue ?? ""}
                  isPending={isPending}
                  isCurrent={isCurrent}
                  onEditChange={(value) => {
                    updateDraft(key, value);
                  }}
                  workflowConfig={workflowConfig}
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
