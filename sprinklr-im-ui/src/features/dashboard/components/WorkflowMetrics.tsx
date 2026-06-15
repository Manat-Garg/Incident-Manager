import type { DashboardWorkflowMetric } from "../../../types/dashboard";
import { formatDuration } from "../utils/formatters";

type WorkflowMetricsProps = {
  metrics: DashboardWorkflowMetric[];
  loading: boolean;
};

// Definitions for each metric acronym, shown faded under the value (always).
const METRIC_DEFINITIONS: Record<string, string> = {
  MTTD: "Mean Time To Detect",
  MTTM: "Mean Time To Mitigate",
  MTTR: "Mean Time To Resolve",
  MTTC: "Mean Time To Close",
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
      {/* MTTD — manual per incident (synced with each incident's lifecycle), so
          there is no aggregate value to show on the dashboard. */}
      <div className="metric-card workflow-metric-card">
        <span className="metric-acronym">MTTD</span>
        <span className="metric-value workflow-value">—</span>
        <span className="metric-definition muted-text">{METRIC_DEFINITIONS.MTTD}</span>
        <span className="metric-samples muted-text">manual</span>
      </div>

      {metrics
        .filter((metric) => metric.label !== "MTTMo")
        .map((metric) => (
        <div key={metric.key} className="metric-card workflow-metric-card">
          <span className="metric-acronym">{metric.label}</span>
          <span className="metric-value workflow-value">
            {metric.value != null ? formatDuration(metric.value) : "—"}
          </span>
          {METRIC_DEFINITIONS[metric.label] ? (
            <span className="metric-definition muted-text">{METRIC_DEFINITIONS[metric.label]}</span>
          ) : null}
          <span className="metric-samples muted-text">
            {metric.samples} {metric.samples === 1 ? "sample" : "samples"}
          </span>
        </div>
      ))}
    </div>
  );
}
