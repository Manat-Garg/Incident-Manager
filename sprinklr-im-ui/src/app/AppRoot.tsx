import { useEffect, useState } from "react";
import "./App.css";
import Dashboard from "../pages/Dashboard/index";
import CustomerList from "../pages/Customers/CustomerList/index";
import CustomerDetail from "../pages/Customers/CustomerDetail/index";

type PageKey =
  | "dashboard"
  | "customers"
  | "customer-detail";

const navItems: Array<{ key: PageKey; label: string }> = [
  { key: "dashboard", label: "Dashboard" },
  { key: "customers", label: "Customers" },
];

export default function App() {
  const [page, setPage] = useState<PageKey>("dashboard");
  const [activeCustomer, setActiveCustomer] = useState("McDonald's");
  const [themeMode, setThemeMode] = useState<"light" | "dark">("light");
  const [accentTheme, setAccentTheme] = useState("cobalt");

  useEffect(() => {
    document.documentElement.dataset.theme = themeMode;
  }, [themeMode]);

  useEffect(() => {
    document.documentElement.dataset.accent = accentTheme;
  }, [accentTheme]);

  function renderPage() {
    switch (page) {
      case "dashboard":
        return <Dashboard />;
      case "customers":
        return (
          <CustomerList
            onSelectCustomer={(name: string) => {
              setActiveCustomer(name);
              setPage("customer-detail");
            }}
          />
        );
      case "customer-detail":
        return (
          <CustomerDetail
            customerName={activeCustomer}
            onBack={() => setPage("customers")}
            onOpenRca={() => {}}
          />
        );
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
        <button className="pill alert-pill" type="button">
          67 Active Incidents
        </button>
        <nav className="nav-stack">
          {navItems.map((item) => (
            <button
              key={item.key}
              className={`nav-item ${page === item.key ? "active" : ""}`}
              type="button"
              onClick={() => setPage(item.key)}
            >
              {item.label}
            </button>
          ))}
        </nav>
        <button className="primary-pill" type="button" disabled>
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
            <div className="theme-controls">
              <button
                className={`theme-switch ${themeMode === "dark" ? "is-dark" : ""}`}
                type="button"
                onClick={() => setThemeMode((prev) => (prev === "light" ? "dark" : "light"))}
                aria-label={`Switch to ${themeMode === "light" ? "dark" : "light"} mode`}
                title={`Switch to ${themeMode === "light" ? "dark" : "light"} mode`}
              >
                <span className="theme-switch-thumb" />
              </button>
              <select
                className="theme-select theme-select-compact"
                value={accentTheme}
                onChange={(event) => setAccentTheme(event.target.value)}
                aria-label="Select theme"
              >
                <option value="cobalt">Cobalt</option>
                <option value="saffron">Saffron</option>
                <option value="verdant">Verdant</option>
                <option value="petal">Petal</option>
              </select>
            </div>
            <button className="topbar-button primary" type="button" disabled>
              + Create CSO
            </button>
          </div>
        </header>

        <section className="app-content">
          {renderPage()}
        </section>
      </div>
    </div>
  );
}