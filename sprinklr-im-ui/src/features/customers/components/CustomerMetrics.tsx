type Metric = {
  label: string;
  value: string;
  tone: string;
};

type CustomerMetricsProps = {
  metrics: Metric[];
};

export default function CustomerMetrics({ metrics }: CustomerMetricsProps) {
  return (
    <div className="customer-metrics">
      {metrics.map((metric) => (
        <div className="customer-metric-card" key={metric.label}>
          <div className={`metric-value ${metric.tone}`}>{metric.value}</div>
          <div className="metric-label">{metric.label}</div>
        </div>
      ))}
    </div>
  );
}
