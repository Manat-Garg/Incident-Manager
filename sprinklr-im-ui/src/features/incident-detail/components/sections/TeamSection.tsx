import { Participant } from "../../../../types/participant";
import InlineInput from "../../../../components/shared/InlineInput";
import { PermissionButton } from "../../../../rbac/components/PermissionButton";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";

type TeamSectionProps = {
  participants: Participant[];
  participantName: string;
  onParticipantNameChange: (value: string) => void;
  onAddParticipant: () => void;
};

export default function TeamSection({
  participants,
  participantName,
  onParticipantNameChange,
  onAddParticipant,
}: TeamSectionProps) {
  return (
    <div className="surface-card">
      <div className="table-header">
        <h3>Stakeholders</h3>
        <PermissionButton
          requires={INCIDENT_UPDATE}
          mode="hidden"
          className="topbar-button"
          onClick={onAddParticipant}
        >
          + Add People
        </PermissionButton>
      </div>
      <div className="team-input-wrapper">
        <InlineInput
          placeholder="Participant name"
          value={participantName}
          onChange={onParticipantNameChange}
        />
      </div>
      <div className="stakeholder-list">
        {participants.length === 0 ? (
          <div>
            <strong>No participants</strong>
            <span className="muted-text">Add one</span>
          </div>
        ) : null}
        {participants.map((participant) => (
          <div key={`${participant.participant_id}-${participant.joined_at}`}>
            <strong>{participant.participant_id}</strong>
            <span className="muted-text">{participant.role}</span>
          </div>
        ))}
      </div>
    </div>
  );
}
