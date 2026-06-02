import { useState, useCallback, useMemo } from "react";
import { LifecycleTimestamps } from "../../utils/lifecycle";
import { buildLifecycleStages } from "../../utils/workflow";
import { formatDuration } from "../../../../utils/duration";
import { WorkflowConfig } from "../../../../types/workflow";
import EditableSectionShell from "../../../../components/shared/EditableSectionShell";
import LifecycleTimelineItem from "../lifecycle/LifecycleTimelineItem";
import LifecycleMetricsDisplay from "../lifecycle/LifecycleMetrics";
import { useCan } from "../../../../rbac/hooks";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";

type IncidentLifecyclePanelProps = {
  lifecycleTimestamps: LifecycleTimestamps | null;
  derivedMetrics: import("../../utils/lifecycle").LifecycleMetric[] | null;
  workflowConfig?: WorkflowConfig;
  onUpdateTimestamp: (key: string, timestamp: string | null) => void;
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
  lifecycleTimestamps,
  derivedMetrics,
  workflowConfig,
  onUpdateTimestamp,
  loading = false,
}: IncidentLifecyclePanelProps) {
  const canEdit = useCan(INCIDENT_UPDATE);
  const [isEditing, setIsEditing] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [draft, setDraft] = useState<Record<string, string>>({});

  const stages = useMemo(
    () => (lifecycleTimestamps ? buildLifecycleStages(lifecycleTimestamps, workflowConfig) : []),
    [lifecycleTimestamps, workflowConfig]
  );

  const hasChanges = useMemo(() => {
    if (!lifecycleTimestamps) return false;
    return Object.entries(draft).some(([key, val]) => {
      return val !== lifecycleTimestamps[key];
    });
  }, [draft, lifecycleTimestamps]);

  const enterEdit = useCallback(() => {
    if (!lifecycleTimestamps) return;
    const initialDraft: Record<string, string> = {};
    for (const [k, v] of Object.entries(lifecycleTimestamps)) {
      if (v) {
        // Convert RFC3339 to datetime-local compatible format (strip timezone)
        const localFormat = v.replace(/\.\d+Z$/, "").replace("Z", "");
        initialDraft[k] = localFormat;
      }
    }
    setDraft(initialDraft);
    setIsEditing(true);
  }, [lifecycleTimestamps]);

  const handleCancel = useCallback(() => {
    setIsEditing(false);
    setDraft({});
  }, []);

  const handleSave = useCallback(async () => {
    if (!lifecycleTimestamps) return;
    setIsSaving(true);
    try {
      for (const stage of stages) {
        const key = stage.key;
        const newVal = draft[key];
        const oldVal = lifecycleTimestamps[key];
        if (newVal !== undefined && newVal !== oldVal) {
          await onUpdateTimestamp(key, newVal || null);
        }
      }
      setIsEditing(false);
      setDraft({});
    } finally {
      setIsSaving(false);
    }
  }, [draft, lifecycleTimestamps, stages, onUpdateTimestamp]);

  const updateDraft = useCallback((key: string, value: string) => {
    setDraft((prev) => ({ ...prev, [key]: value }));
  }, []);

  const totalStages = stages.length;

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
          <div className="lifecycle-timeline">
            {stages.map((stage, index) => {
              const key = stage.key;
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
                  onEditChange={(value) => {
                    updateDraft(key, value);
                  }}
                  workflowConfig={workflowConfig}
                />
              );
            })}
          </div>

          <LifecycleMetricsDisplay metrics={derivedMetrics} />
        </>
      )}
    </EditableSectionShell>
  );
}
