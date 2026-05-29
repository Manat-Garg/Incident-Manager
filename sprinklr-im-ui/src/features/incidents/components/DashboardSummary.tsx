import { SummaryIcon } from "../../../components/icons/DashboardIcons";

type Summary = {
  total: number;
  active: number;
  pending: number;
  resolved: number;
};

type DashboardSummaryProps = {
  summary: Summary;
};

export default function DashboardSummary({ summary }: DashboardSummaryProps) {
  return (
    <div className="card-grid four story-card" data-depth="1.2">
      <div className="stat-card summary-card blue">
        <div className="summary-icon">
          <SummaryIcon type="total" />
        </div>
        <div className="summary-value">{summary.total}</div>
        <div className="summary-label">Total Incidents</div>
      </div>
      <div className="stat-card summary-card red">
        <div className="summary-icon">
          <SummaryIcon type="active" />
        </div>
        <div className="summary-value">{summary.active}</div>
        <div className="summary-label">Active</div>
      </div>
      <div className="stat-card summary-card purple">
        <div className="summary-icon">
          <SummaryIcon type="pending" />
        </div>
        <div className="summary-value">{summary.pending}</div>
        <div className="summary-label">Pending</div>
      </div>
      <div className="stat-card summary-card green">
        <div className="summary-icon">
          <SummaryIcon type="resolved" />
        </div>
        <div className="summary-value">{summary.resolved}</div>
        <div className="summary-label">Resolved</div>
      </div>
    </div>
  );
}
