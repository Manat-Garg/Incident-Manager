const trends = [
  { label: "MTTD", value: "6m 2s", trend: "-8%", tone: "blue" },
  { label: "MTTA", value: "8m 24s", trend: "-8%", tone: "purple" },
  { label: "MTTM", value: "31m", trend: "-11%", tone: "orange" },
  { label: "MTTR", value: "1h 12m", trend: "-5%", tone: "green" },
];

export default function DashboardTrends() {
  return (
    <div className="story-card" data-depth="1.35">
      <div className="section-header">
        <h3>Trends</h3>
        <button className="link-button" type="button">
          View all metrics -&gt;
        </button>
      </div>
      <div className="card-grid four">
        {trends.map((trend) => (
          <div className={`trend-card ${trend.tone}`} key={trend.label}>
            <div className="trend-header">
              <span className="trend-label">{trend.label}</span>
              <span className="trend-change">{trend.trend}</span>
            </div>
            <svg viewBox="0 0 140 36" className="trend-line" aria-hidden="true">
              <path
                d="M0 26 C20 20, 30 22, 50 20 S90 16, 110 18 S130 20, 140 14"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
              />
            </svg>
            <div className="trend-value">{trend.value}</div>
            <div className="muted-text">Avg {trend.label} · last 30 days</div>
          </div>
        ))}
      </div>
    </div>
  );
}
