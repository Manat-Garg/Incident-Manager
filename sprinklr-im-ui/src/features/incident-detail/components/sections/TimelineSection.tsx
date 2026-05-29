import { TimelineEntry } from "../../../../types/timeline";
import TimelineEventGroup from "../timeline/TimelineEventGroup";
import TimelineEventEntry from "../timeline/TimelineEventEntry";

type TimelineSectionProps = {
  timelineEntries: TimelineEntry[];
  timelineTitle: string;
  timelineDescription: string;
  onTimelineTitleChange: (value: string) => void;
  onTimelineDescriptionChange: (value: string) => void;
  onAddEntry: () => void;
  loading?: boolean;
};

export default function TimelineSection({
  timelineEntries,
  timelineTitle,
  timelineDescription,
  onTimelineTitleChange,
  onTimelineDescriptionChange,
  onAddEntry,
  loading = false,
}: TimelineSectionProps) {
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
        <TimelineEventGroup entries={timelineEntries} />
      )}

      <div className="timeline-form-wrapper">
        <TimelineEventEntry
          title={timelineTitle}
          description={timelineDescription}
          onTitleChange={onTimelineTitleChange}
          onDescriptionChange={onTimelineDescriptionChange}
          onSubmit={onAddEntry}
          disabled={loading}
        />
      </div>
    </div>
  );
}
