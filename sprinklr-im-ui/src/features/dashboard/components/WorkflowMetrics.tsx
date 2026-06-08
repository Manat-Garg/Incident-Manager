import type { DashboardWorkflowMetric } from "../../../types/dashboard";
import { formatDuration } from "../utils/formatters";

type WorkflowMetricsProps = {
  metrics: DashboardWorkflowMetric[];
  loading: boolean;
};

export default function WorkflowMetrics({ metrics, loading }: WorkflowMetricsProps) {
  if (loading) {
    const skeletonCount = Math.max(metrics.length, 4);
    return (
      <div className="dashboard-metrics-grid">
        {Array.from({ length: skeletonCount }).map((_, i) => (
          <div key={i} className="metric-card workflow-skeleton">
            <span className="metric-acronym skeleton-line" style={{ width: "50%" }} />
            <span className="metric-label skeleton-line" style={{ width: "70%" }} />
            <span className="metric-value skeleton-line" style={{ width: "45%" }} />
          </div>
        ))}
      </div>
    );
  }

  return (
    <div className="dashboard-metrics-grid">
      {metrics.map((metric) => (
        <div key={metric.key} className="metric-card workflow-metric-card">
          <span className="metric-acronym">{metric.label}</span>
          <span className="metric-value workflow-value">
            {metric.value !== null ? formatDuration(metric.value) : "—"}
          </span>
          <span className="metric-samples muted-text">
            {metric.samples} {metric.samples === 1 ? "sample" : "samples"}
          </span>
        </div>
      ))}
    </div>
  );
}
