import { PermissionButton } from "../../../../rbac/components/PermissionButton";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";

type TimelineEventEntryProps = {
  title: string;
  description: string;
  onTitleChange: (value: string) => void;
  onDescriptionChange: (value: string) => void;
  onSubmit: () => void;
  disabled?: boolean;
};

export default function TimelineEventEntry({
  title,
  description,
  onTitleChange,
  onDescriptionChange,
  onSubmit,
  disabled = false,
}: TimelineEventEntryProps) {
  const formDisabled = disabled;

  return (
    <div className="timeline-event-form">
      <input
        className="search-input"
        placeholder="Title"
        value={title}
        onChange={(e) => onTitleChange(e.target.value)}
        disabled={formDisabled}
      />
      <textarea
        className="search-input"
        rows={2}
        placeholder="Description"
        value={description}
        onChange={(e) => onDescriptionChange(e.target.value)}
        disabled={formDisabled}
      />
      <PermissionButton
        requires={INCIDENT_UPDATE}
        mode="disabled"
        disabledTooltip="You do not have permission to add timeline entries."
        className="topbar-button"
        onClick={onSubmit}
        disabled={formDisabled || !title.trim() || !description.trim()}
      >
        Add Entry
      </PermissionButton>
    </div>
  );
}
