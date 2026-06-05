import { useParams, useNavigate } from "react-router-dom";
import CustomerMetrics from "../../../features/customers/components/CustomerMetrics";
import Breadcrumbs from "../../../components/navigation/Breadcrumbs";

const incidents = [
  {
    id: "INC-071",
    title: "Campaign Analytics Timeout",
    severity: "P2",
    status: "Active",
    service: "ML Platform",
    startedAt: "Mar 31, 7:00 AM",
    duration: "4h 42m",
  },
  {
    id: "INC-072",
    title: "CRM Sync Failure",
    severity: "P3",
    status: "Investigating",
    service: "API Gateway",
    startedAt: "Mar 30, 5:00 PM",
    duration: "2h",
  },
  {
    id: "INC-073",
    title: "Data Export Delay",
    severity: "P3",
    status: "Resolved",
    service: "Database",
    startedAt: "Mar 29, 2:00 PM",
    duration: "40m",
  },
];

export default function CustomerDetail() {
  const { customerId } = useParams<{ customerId: string }>();
  const navigate = useNavigate();
  const name = decodeURIComponent(customerId ?? "L'OREAL");

  return (
    <div className="page-content customer-detail">
      <Breadcrumbs
        items={[
          { label: "Home", href: "/" },
          { label: "Customers", href: "/customers" },
          { label: name },
        ]}
      />
      <div className="customer-detail-header">
        <button className="ghost-icon" type="button" onClick={() => navigate("/customers")}>
          x
        </button>
      </div>

      <div className="customer-title">
        <h2>{name}</h2>
        <div className="customer-meta">
          <span className="tag-pill customer">Enterprise</span>
          <span>Consumer Goods</span>
          <span>CSM: Priya Nair</span>
          <span>Last incident: 5h ago</span>
        </div>
      </div>

      <CustomerMetrics
        metrics={[
          { label: "Total Incidents", value: "11", tone: "blue" },
          { label: "Active", value: "1", tone: "red" },
          { label: "Investigating", value: "2", tone: "orange" },
          { label: "Pending", value: "1", tone: "purple" },
          { label: "Resolved", value: "7", tone: "green" },
        ]}
      />

      <div className="customer-trends">
        <div className="section-header">
          <h3>Trends</h3>
          <button className="link-button" type="button">View all metrics -&gt;</button>
        </div>
        <div className="filter-row">
          <div className="search-field">
            <span className="search-icon">Q</span>
            <input className="search-input" placeholder="Search incidents..." />
          </div>
          <select className="filter-select">
            <option>All Severity</option>
          </select>
          <select className="filter-select">
            <option>All Status</option>
          </select>
        </div>
      </div>

      <div className="table-card">
        <div className="table-header">
          <h3>Recent Incidents</h3>
        </div>
        <table className="table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Title</th>
              <th>Severity</th>
              <th>Status</th>
              <th>Service</th>
              <th>Started At</th>
              <th>Duration</th>
            </tr>
          </thead>
          <tbody>
            {incidents.map((incident) => (
              <tr key={incident.id}>
                <td className="link-text">{incident.id}</td>
                <td>{incident.title}</td>
                <td><span className={`badge ${incident.severity === "P2" ? "orange" : "green"}`}>{incident.severity}</span></td>
                <td><span className="muted-text">{incident.status}</span></td>
                <td className="muted-text">{incident.service}</td>
                <td className="muted-text">{incident.startedAt}</td>
                <td className="muted-text">{incident.duration}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="customer-cso">
        <div className="section-header">
          <h3>CSO History</h3>
          <span className="muted-text">3 total CSOs</span>
        </div>
        <div className="cso-group">
          <span className="status-pill"><span className="status-dot active" /> Active CSOs</span>
          <span className="muted-text">2 open</span>
        </div>
        <div className="cso-card-list">
          {incidents.slice(0, 2).map((incident) => (
            <div className="cso-card-item" key={`cso-${incident.id}`}>
              <div>
                <div className="cso-card-title">
                  <span className="link-text">{incident.id}</span>
                  <span className={`badge ${incident.severity === "P2" ? "orange" : "green"}`}>{incident.severity}</span>
                  <span className="muted-text">{incident.status}</span>
                </div>
                <div className="cso-card-name">{incident.title}</div>
                <div className="cso-card-meta">{incident.startedAt} · {incident.service} · {incident.duration}</div>
              </div>
              <button className="topbar-button ghost" type="button" onClick={() => navigate("/incidents")}>RCA</button>
            </div>
          ))}
        </div>
        <div className="cso-group">
          <span className="status-pill"><span className="status-dot resolved" /> Past CSOs</span>
          <span className="muted-text">1 resolved</span>
        </div>
        <div className="table-card">
          <table className="table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Title</th>
                <th>Severity</th>
                <th>Service</th>
                <th>Resolved</th>
                <th>Duration</th>
                <th>RCA</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <td className="link-text">INC-073</td>
                <td>Data Export Delay</td>
                <td><span className="badge green">P3</span></td>
                <td className="muted-text">Database</td>
                <td className="muted-text">Mar 29, 2:00 PM</td>
                <td className="muted-text">40m</td>
                <td>
                  <button className="topbar-button ghost" type="button" onClick={() => navigate("/incidents")}>RCA</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div className="customer-bridge">
        <div className="section-header">
          <h3>Active Bridges</h3>
        </div>
        <div className="bridge-alert">
          <div>
            <strong>BRG-2341</strong>
            <div className="muted-text">Started Mar 31 · 1 incident</div>
          </div>
          <span className="meeting-status live">LIVE</span>
        </div>
      </div>
    </div>
  );
}