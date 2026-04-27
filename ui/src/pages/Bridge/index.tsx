import { useState } from "react";

const stakeholderRows = [
  { name: "Rajeev Mehta", role: "CTO · Engineering", access: "Can View" },
  { name: "Sarah Chen", role: "VP Engineering", access: "Can View" },
  { name: "James Okonkwo", role: "VP Operations", access: "Can View" },
  { name: "Lisa Patel", role: "Director of SRE", access: "Restricted" },
];

const meetingRows = [
  {
    title: "P1 Bridge - Database Connection Failure",
    meetingId: "891 234 567",
    time: "Today, 11:00 AM · 60 min · 5 participants",
    status: "LIVE",
  },
  {
    title: "P2 War Room - API Latency",
    meetingId: "442 890 231",
    time: "Today, 12:00 PM · 30 min · 3 participants",
    status: "Upcoming",
  },
];

export default function BridgePage() {
  const [tab, setTab] = useState<"stakeholders" | "meetings">("stakeholders");

  return (
    <div className="page-content">
      <header className="page-header">
        <div>
          <h1>Bridge Handling</h1>
          <p>Manage stakeholders, visibility, and bridge meetings</p>
        </div>
        <button className="topbar-button primary" type="button">+ New Bridge</button>
      </header>

      <div className="surface-card">
        <div className="tab-row">
          <button
            className={`tab-pill ${tab === "stakeholders" ? "active" : ""}`}
            type="button"
            onClick={() => setTab("stakeholders")}
          >
            Stakeholders (15)
          </button>
          <button
            className={`tab-pill ${tab === "meetings" ? "active" : ""}`}
            type="button"
            onClick={() => setTab("meetings")}
          >
            Meetings (5)
          </button>
        </div>

        {tab === "stakeholders" ? (
          <div className="card-grid three" style={{ marginTop: 16 }}>
            <div className="stat-card blue">
              <h3>Total Stakeholders</h3>
              <div className="stat-value">15</div>
            </div>
            <div className="stat-card green">
              <h3>Can View Incident</h3>
              <div className="stat-value">10</div>
            </div>
            <div className="stat-card orange">
              <h3>View Restricted</h3>
              <div className="stat-value">5</div>
            </div>
          </div>
        ) : null}

        {tab === "stakeholders" ? (
          <div className="surface-card" style={{ marginTop: 16 }}>
            <div className="table-header">
              <h3>Leaders</h3>
              <button className="topbar-button" type="button">+ Add Person</button>
            </div>
            <table className="table">
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Role</th>
                  <th>Access</th>
                </tr>
              </thead>
              <tbody>
                {stakeholderRows.map((row) => (
                  <tr key={row.name}>
                    <td>{row.name}</td>
                    <td>{row.role}</td>
                    <td>
                      <span className={`badge ${row.access === "Can View" ? "green" : "red"}`}>
                        {row.access}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : null}

        {tab === "meetings" ? (
          <div className="card-grid" style={{ marginTop: 16 }}>
            <div className="surface-card">
              <div className="table-header">
                <h3>Schedule New Bridge</h3>
                <button className="topbar-button" type="button">Schedule Bridge</button>
              </div>
              <div className="form-grid">
                <input className="search-input" placeholder="Bridge meeting title..." />
                <input className="search-input" placeholder="XXX XXX XXX" />
                <input className="search-input" placeholder="https://teams.microsoft.com/..." />
                <input className="search-input" placeholder="Today, 2:00 PM" />
              </div>
            </div>

            {meetingRows.map((row) => (
              <div className="surface-card" key={row.title}>
                <div className="table-header">
                  <h3>{row.title}</h3>
                  <span className={`badge ${row.status === "LIVE" ? "red" : "blue"}`}>
                    {row.status}
                  </span>
                </div>
                <p className="muted-text">{row.time}</p>
                <div className="info-row">
                  <div>
                    <span className="muted-text">Meeting ID</span>
                    <div className="tag">{row.meetingId}</div>
                  </div>
                  <div>
                    <span className="muted-text">Meeting URL</span>
                    <div className="link-text">Join Teams Meeting</div>
                  </div>
                </div>
              </div>
            ))}
          </div>
        ) : null}
      </div>
    </div>
  );
}
