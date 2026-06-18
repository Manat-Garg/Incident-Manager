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
      {/* MTTD is now an aggregate (average of each incident's manually-recorded
          MTTD) supplied by the backend as a workflow metric, so it renders
          through the same map as MTTR/MTTM/MTTC below. */}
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
