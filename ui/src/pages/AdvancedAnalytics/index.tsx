export default function AdvancedAnalytics() {
  return (
    <div className="page-content">
      <header className="page-header">
        <div>
          <h1>Advanced Analytics</h1>
          <p>Real-time trends, metrics, and recurring incident analysis</p>
        </div>
      </header>

      <div className="card-grid four">
        <div className="stat-card blue">
          <h3>MTTD</h3>
          <div className="stat-value">6m 2s</div>
        </div>
        <div className="stat-card purple">
          <h3>MTTA</h3>
          <div className="stat-value">8m 24s</div>
        </div>
        <div className="stat-card orange">
          <h3>MTTM</h3>
          <div className="stat-value">31m</div>
        </div>
        <div className="stat-card green">
          <h3>MTTR</h3>
          <div className="stat-value">1h 12m</div>
        </div>
      </div>

      <div className="surface-card">
        <div className="table-header">
          <h3>Trends</h3>
          <span className="link-text">View all metrics</span>
        </div>
        <div className="card-grid four">
          {[
            "Incident Volume",
            "Critical Escalations",
            "Customer Impact",
            "Resolution SLA",
          ].map((label) => (
            <div className="surface-card" key={label}>
              <div className="trend-row">
                <strong>{label}</strong>
                <span className="trend-delta">-6%</span>
              </div>
              <div className="trend-line" />
              <div className="trend-value">Last 30 days</div>
              <div className="muted-text">Stable trendline</div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}