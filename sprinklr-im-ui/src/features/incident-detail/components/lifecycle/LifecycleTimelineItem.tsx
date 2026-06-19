import { LifecycleStage } from "../../utils/lifecycle";

type LifecycleTimelineItemProps = {
  stage: LifecycleStage;
  tone: "red" | "orange" | "yellow" | "lime" | "green";
  durationFromPrev: string | null;
  isEditing: boolean;
  editValue: string;
  isFuture: boolean;
  isCurrent: boolean;
  isTimingEditable: boolean;
  onEditChange: (value: string) => void;
};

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
  tone,
  durationFromPrev,
  isEditing,
  editValue,
  isFuture,
  isCurrent,
  isTimingEditable,
  onEditChange,
}: LifecycleTimelineItemProps) {
  const isSet = Boolean(stage.timestamp);
  const lockedTitle = isTimingEditable ? "" : "Timings cannot be updated while the state is pending";
  const cardClasses = [
    "lifecycle-card",
    isEditing ? "editing" : "",
    isEditing && !isTimingEditable ? "lifecycle-card-locked" : "",
    isCurrent ? `lifecycle-card-current lifecycle-badge-${tone}` : "",
  ].filter(Boolean).join(" ");

  return (
    <div className={`lifecycle-timeline-item ${isFuture ? "pending" : "completed"} ${isCurrent ? "current-state" : ""}`}>
      <div className="lifecycle-timeline-card-wrapper">
        <div className={cardClasses}>
          <div className="lifecycle-card-header">
            <span className={`lifecycle-card-badge lifecycle-badge-${tone}`}>
              {stage.label}
            </span>
            {durationFromPrev && (
              <span className="lifecycle-card-duration">+ {durationFromPrev}</span>
            )}
          </div>

          {isEditing ? (
            <div className="lifecycle-card-edit">
              {!isTimingEditable && (
                <span className="lifecycle-pending-helper">
                  Timings cannot be updated while the state is pending
                </span>
              )}
              <input
                type="datetime-local"
                step={1}
                className="search-input lifecycle-datetime-input"
                value={editValue}
                onChange={(e) => onEditChange(e.target.value)}
                disabled={!isTimingEditable}
                title={lockedTitle}
              />
            </div>
          ) : (
            <div className="lifecycle-card-body">
              <span className={`lifecycle-card-timestamp ${isSet ? "" : "muted-text"}`}>
                {formatTimestamp(stage.timestamp)}
              </span>
              {isFuture && <span className="lifecycle-card-pending">PENDING</span>}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
