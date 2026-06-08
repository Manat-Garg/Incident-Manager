import { LifecycleStage } from "../../utils/lifecycle";
import { statusTone } from "../../utils/workflow";
import { WorkflowConfig } from "../../../../types/workflow";

type LifecycleTimelineItemProps = {
  stage: LifecycleStage;
  index: number;
  total: number;
  durationFromPrev: string | null;
  isEditing: boolean;
  isLast: boolean;
  editValue: string;
  isPending: boolean;
  isCurrent: boolean;
  onEditChange: (value: string) => void;
  workflowConfig?: WorkflowConfig;
};

function getStageTone(index: number, total: number): string {
  const progress = total <= 1 ? 0 : index / (total - 1);
  if (progress <= 0.25) return "red";
  if (progress <= 0.5) return "orange";
  if (progress <= 0.75) return "yellow";
  return "green";
}

function formatTimestamp(ts: string | null): string {
  if (!ts) return "Not recorded";
  try {
    const d = new Date(ts);
    return d.toLocaleString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  } catch {
    return String(ts);
  }
}

export default function LifecycleTimelineItem({
  stage,
  index,
  total,
  durationFromPrev,
  isEditing,
  isLast,
  editValue,
  isPending,
  isCurrent,
  onEditChange,
  workflowConfig,
}: LifecycleTimelineItemProps) {
  const tone = getStageTone(index, total);
  const isSet = Boolean(stage.timestamp);
  const semanticTone = statusTone(stage.key, workflowConfig);

  return (
    <div className={`lifecycle-timeline-item ${isSet ? "completed" : "pending"} ${isCurrent ? "current-state" : ""}`}>
      <div className="lifecycle-timeline-node-row">
        <div className={`lifecycle-node lifecycle-node-${tone}`}>
        </div>
        {!isLast && <div className={`lifecycle-connector lifecycle-connector-${tone}`} />}
      </div>

      <div className="lifecycle-timeline-card-wrapper">
        <div className={`lifecycle-card ${isEditing ? "editing" : ""} ${isCurrent ? `lifecycle-card-current lifecycle-badge-${semanticTone}` : ""}`}>
          <div className="lifecycle-card-header">
            <span className={`lifecycle-card-badge lifecycle-badge-${statusTone(stage.key, workflowConfig)}`}>
              {stage.label}
            </span>
            {durationFromPrev && (
              <span className="lifecycle-card-duration">+ {durationFromPrev}</span>
            )}
          </div>

          {isEditing ? (
            <div className="lifecycle-card-edit">
              <input
                type="datetime-local"
                step={1}
                className="search-input lifecycle-datetime-input"
                value={editValue}
                onChange={(e) => onEditChange(e.target.value)}
                disabled={isPending}
                title={isPending ? "Timings cannot be updated while the state is pending" : ""}
              />
              {isPending && (
                <span className="lifecycle-pending-helper">
                  Timings cannot be updated while the state is pending
                </span>
              )}
            </div>
          ) : (
            <div className="lifecycle-card-body">
              <span className={`lifecycle-card-timestamp ${isSet ? "" : "muted-text"}`}>
                {formatTimestamp(stage.timestamp)}
              </span>
              {!isSet && <span className="lifecycle-card-pending">Pending</span>}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
