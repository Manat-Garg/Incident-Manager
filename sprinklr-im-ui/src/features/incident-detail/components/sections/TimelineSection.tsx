import { useState } from "react";
import { TimelineEntry } from "../../../../types/timeline";
import TimelineEventGroup from "../timeline/TimelineEventGroup";

const PREVIEW_COUNT = 2;

type TimelineSectionProps = {
  timelineEntries: TimelineEntry[];
  loading?: boolean;
};

export default function TimelineSection({
  timelineEntries,
  loading = false,
}: TimelineSectionProps) {
  const [expanded, setExpanded] = useState(false);

  const visibleEntries = expanded
    ? timelineEntries
    : timelineEntries.slice(-PREVIEW_COUNT);

  return (
    <div className="surface-card timeline-section">
      <div className="table-header">
        <h3>Timeline</h3>
        <span className="badge blue">{timelineEntries.length} events</span>
      </div>

      {loading && timelineEntries.length === 0 ? (
        <div className="muted-text section-empty-state">
          Loading timeline...
        </div>
      ) : timelineEntries.length === 0 ? (
        <div className="muted-text section-empty-state">
          No timeline entries yet.
        </div>
      ) : (
        <>
          <TimelineEventGroup entries={visibleEntries} />
          {timelineEntries.length > PREVIEW_COUNT && (
            <button
              className="timeline-toggle-button"
              type="button"
              onClick={() => setExpanded(!expanded)}
            >
              {expanded ? "Show Less" : "Show More"}
            </button>
          )}
        </>
      )}
    </div>
  );
}
