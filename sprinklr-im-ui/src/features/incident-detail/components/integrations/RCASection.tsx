import { mapToRCAIntegration } from "../../utils/integrations";
import IntegrationCard from "./IntegrationCard";
import { PermissionButton } from "../../../../rbac/components/PermissionButton";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";

type RCASectionProps = {
  isRcaApproved: boolean | null;
  approvedBy?: string | null;
  approvedAt?: string | null;
  onApproveRCA: () => void;
  onOpenRca: () => void;
};

export default function RCASection({ isRcaApproved, approvedBy, approvedAt, onApproveRCA, onOpenRca }: RCASectionProps) {
  const rca = mapToRCAIntegration(isRcaApproved);
  // Override with real approval data if available
  const effectiveApprover = approvedBy ?? rca.approver;
  const effectiveApprovedAt = approvedAt ?? rca.approvedAt;

  return (
    <IntegrationCard
      title="Root Cause Analysis"
      providerIcon="📋"
      syncStatus={rca.isApproved ? "synced" : "pending"}
      actions={
        <div className="integration-actions-row">
          <PermissionButton
            requires={INCIDENT_UPDATE}
            mode="hidden"
            className={`topbar-button ${rca.isApproved ? "" : "primary"}`}
            onClick={onApproveRCA}
            disabled={rca.isApproved}
          >
            {rca.isApproved ? "Approved" : "Approve RCA"}
          </PermissionButton>
          <button className="topbar-button" type="button" onClick={onOpenRca}>
            View RCA
          </button>
        </div>
      }
    >
      <div className="integration-fields">
        <div className="integration-field-row">
          <div className="integration-field">
            <span className="integration-field-label">Review State</span>
            <span className={`integration-field-value ${rca.isApproved ? "value-green" : "value-orange"}`}>
              {rca.reviewState}
            </span>
          </div>
          <div className="integration-field">
            <span className="integration-field-label">Status</span>
            <span className={`integration-field-value ${rca.isApproved ? "value-green" : ""}`}>
              {rca.status.toUpperCase()}
            </span>
          </div>
        </div>
        {rca.isApproved && effectiveApprover ? (
          <div className="integration-field-row">
            <div className="integration-field">
              <span className="integration-field-label">Approved By</span>
              <span className="integration-field-value">{effectiveApprover}</span>
            </div>
            <div className="integration-field">
              <span className="integration-field-label">Approved At</span>
              <span className="integration-field-value">
                {effectiveApprovedAt ? new Date(effectiveApprovedAt).toLocaleString() : "—"}
              </span>
            </div>
          </div>
        ) : null}
      </div>
    </IntegrationCard>
  );
}
