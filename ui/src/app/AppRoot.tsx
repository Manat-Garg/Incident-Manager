import { useState } from "react";
import "./App.css";
import Dashboard from "../pages/Dashboard/index";
import IncidentDetail from "../pages/IncidentDetail";
import AdvancedAnalytics from "../pages/Advanced Analytics /index";
import BridgePage from "../pages/Bridge/index";
import CustomerList from "../pages/Customers/CustomerList /index";
import CustomerDetail from "../pages/Customers/CustomerDetail/index";
import CSOPage from "../pages/CSO/index";
import RCAPage from "../pages/RCApage/index";

type PageKey =
  | "dashboard"
  | "incidents"
  | "metrics"
  | "bridge"
  | "customers"
  | "customer-detail"
  | "create-cso"
  | "rca";

const navItems: Array<{ key: PageKey; label: string }>= [
  { key: "dashboard", label: "Dashboard" },
  { key: "incidents", label: "Incidents" },
  { key: "metrics", label: "Metrics" },
  { key: "bridge", label: "Bridge" },
  { key: "customers", label: "Customers" },
];

export default function AppRoot() {
  const [page, setPage] = useState<PageKey>("create-cso");
  const [activeCustomer, setActiveCustomer] = useState("McDonald's");

  function renderPage() {
    switch (page) {
      case "dashboard":
        return <Dashboard />;
      case "incidents":
        return <IncidentDetail />;
      case "metrics":
        return <AdvancedAnalytics />;
      case "bridge":
        return <BridgePage />;
      case "customers":
        return (
          <CustomerList
            onSelectCustomer={(name) => {
              setActiveCustomer(name);
              setPage("customer-detail");
            }}
          />
        );
      case "customer-detail":
        return <CustomerDetail customerName={activeCustomer} />;
      case "create-cso":
        return <CSOPage />;
      case "rca":
        return <RCAPage />;
      default:
        return <Dashboard />;
    }
  }

  return (
    <div className="app-shell">
      <aside className="app-sidebar">
        <div className="brand-block">
          <div className="brand-mark">IM</div>
          <div>
            <div className="brand-title">INCIDENT</div>
            <div className="brand-subtitle">MANAGER</div>
          </div>
        </div>
        <button className="pill alert-pill" type="button" data-tooltip="Active incidents right now">
          54 Active Incidents
        </button>
        <nav className="nav-stack">
          {navItems.map((item) => (
            <button
              key={item.key}
              className={`nav-item ${page === item.key ? "active" : ""}`}
              type="button"
              onClick={() => setPage(item.key)}
              data-tooltip={`Open ${item.label}`}
            >
              {item.label}
            </button>
          ))}
        </nav>
        <button
          className="primary-pill"
          type="button"
          onClick={() => setPage("create-cso")}
          data-tooltip="Create a new CSO"
        >
          + Create CSO
        </button>
      </aside>

      <div className="app-main">
        <header className="app-topbar">
          <div className="topbar-left">
            <h1>Incident Manager</h1>
            <p>Real-time operations overview · Sprinklr Platform</p>
          </div>
          <div className="topbar-actions">
            <div className="last-updated">
              <span>Last updated</span>
              <strong>Mar 31, 11:42 AM</strong>
            </div>
            <button
              className="topbar-button primary"
              type="button"
              onClick={() => setPage("create-cso")}
              data-tooltip="Open CSO form"
            >
              + Create CSO
            </button>
            <button
              className="topbar-button"
              type="button"
              onClick={() => setPage("bridge")}
              data-tooltip="Go to bridge handling"
            >
              Handle Bridge
            </button>
            <button
              className="topbar-button ghost"
              type="button"
              onClick={() => setPage("rca")}
              data-tooltip="Open RCA summary"
            >
              View RCA
            </button>
          </div>
        </header>

        <section className="app-content">{renderPage()}</section>
      </div>
    </div>
  );
}