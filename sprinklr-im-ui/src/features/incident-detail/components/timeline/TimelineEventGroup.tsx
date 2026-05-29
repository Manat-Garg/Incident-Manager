import { TimelineEntry } from "../../../../types/timeline";
import { groupEntriesByDate } from "./utils";
import TimelineEventRenderer from "./TimelineEventRenderer";

type TimelineEventGroupProps = {
  entries: TimelineEntry[];
};

export default function TimelineEventGroup({ entries }: TimelineEventGroupProps) {
  const groups = groupEntriesByDate(entries);
  const dates = Array.from(groups.keys()).sort(
    (a, b) => new Date(b).getTime() - new Date(a).getTime()
  );

  return (
    <div className="timeline-groups">
      {dates.map((date) => (
        <div key={date} className="timeline-group">
          <div className="timeline-group-header">
            <span className="timeline-group-line" />
            <span className="timeline-group-label">{date}</span>
            <span className="timeline-group-line" />
          </div>
          <ul className="timeline-list">
            {groups.get(date)?.map((entry) => (
              <TimelineEventRenderer key={entry.id} entry={entry} />
            ))}
          </ul>
        </div>
      ))}
    </div>
  );
}
