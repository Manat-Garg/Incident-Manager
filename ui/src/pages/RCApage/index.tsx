export default function RCAPage() {
  return (
    <div className="page-content">
      <header className="page-header">
        <div>
          <h1>Root Cause Analysis</h1>
          <p>INC-003 · Login Timeout Error · AI Draft v1</p>
        </div>
        <div className="action-row">
          <button className="topbar-button primary" type="button">Full RCA</button>
          <button className="topbar-button" type="button">Summary</button>
          <button className="topbar-button" type="button">Copy</button>
          <button className="topbar-button ghost" type="button">Share with Stakeholders</button>
        </div>
      </header>

      <div className="surface-card">
        <h3 className="section-title">Executive Summary</h3>
        <p className="muted-text">
          On 3:10 PM, Mar 30, a P2 severity incident was detected affecting the Authentication service.
          The incident, classified as "Login Timeout Error", impacted approximately 4,200 users across
          the EU-West-1 region. The Backend team responded and is actively working on resolution. Mean
          time to detect was 3m 22s, with acknowledgement in 5m 18s and mitigation completed in —.
        </p>
      </div>

      <div className="surface-card">
        <h3 className="section-title">Incident Timeline</h3>
        <ul className="timeline-list">
          <li><strong>3:10 PM</strong> Multiple user reports of login failures received</li>
          <li><strong>3:18 PM</strong> OAuth token service showing increased error rate (12%)</li>
          <li><strong>3:25 PM</strong> Token refresh endpoint experiencing 30s timeouts</li>
          <li><strong>3:40 PM</strong> Rollback of latest auth service deployment initiated</li>
        </ul>
      </div>

      <div className="surface-card">
        <h3 className="section-title">Root Cause Analysis</h3>
        <p className="muted-text">
          Initial analysis indicates the root cause was an authentication layer failure triggered by a
          configuration anomaly in the service layer. The Backend team has identified contributing factors
          including deployment drift, traffic surge, and insufficient alerting thresholds.
        </p>
      </div>
    </div>
  );
}