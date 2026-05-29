type IntegrationCardProps = {
  title: string;
  providerIcon?: string;
  syncStatus?: "synced" | "pending" | "failed" | "not_linked";
  children: React.ReactNode;
  actions?: React.ReactNode;
  className?: string;
};

function syncBadgeClass(status: string): string {
  switch (status) {
    case "synced":
      return "badge green";
    case "pending":
      return "badge orange";
    case "failed":
      return "badge red";
    default:
      return "badge blue";
  }
}

export default function IntegrationCard({
  title,
  providerIcon,
  syncStatus,
  children,
  actions,
  className = "",
}: IntegrationCardProps) {
  return (
    <div className={`surface-card integration-card ${className}`}>
      <div className="integration-card-header">
        <div className="integration-card-title-row">
          {providerIcon ? <span className="integration-card-icon">{providerIcon}</span> : null}
          <h3 className="integration-card-title">{title}</h3>
        </div>
        <div className="integration-card-meta">
          {syncStatus ? (
            <span className={syncBadgeClass(syncStatus)}>
              {syncStatus === "synced" ? "Synced" : syncStatus === "pending" ? "Pending" : syncStatus === "failed" ? "Failed" : "Not Linked"}
            </span>
          ) : null}
        </div>
      </div>

      <div className="integration-card-body">{children}</div>

      {actions ? <div className="integration-card-actions">{actions}</div> : null}
    </div>
  );
}
