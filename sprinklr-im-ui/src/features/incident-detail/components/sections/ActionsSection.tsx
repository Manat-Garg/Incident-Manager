import { PermissionButton } from "../../../../rbac/components/PermissionButton";
import { INCIDENT_CLOSE, INCIDENT_TRANSITION } from "../../../../rbac/permissions";

type ActionsSectionProps = {
  onCloseCso: () => void;
};

export default function ActionsSection({ onCloseCso }: ActionsSectionProps) {
  return (
    <div className="surface-card">
      <h3 className="section-title">Actions</h3>
      <div className="action-stack">
        <PermissionButton
          requires={INCIDENT_CLOSE}
          mode="disabled"
          disabledTooltip="You do not have permission to close incidents."
          className="topbar-button"
          onClick={onCloseCso}
        >
          Mark Resolved / Close CSO
        </PermissionButton>
      </div>
    </div>
  );
}
