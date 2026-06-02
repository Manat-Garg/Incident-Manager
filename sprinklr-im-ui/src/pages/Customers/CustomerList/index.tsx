import { useNavigate } from "react-router-dom";
import Breadcrumbs from "../../../components/navigation/Breadcrumbs";

export default function CustomerList() {
  const navigate = useNavigate();
  const customers = [
    { name: "Microsoft", accent: "accent-blue", mark: "MS" },
    { name: "Google", accent: "accent-red", mark: "G" },
    { name: "Meta", accent: "accent-blue", mark: "M" },
    { name: "Samsung", accent: "accent-purple", mark: "S" },
    { name: "Amazon", accent: "accent-orange", mark: "A" },
    { name: "McDonald's", accent: "accent-orange", mark: "Mc" },
    { name: "L'Oreal", accent: "accent-purple", mark: "LO" },
    { name: "Cisco", accent: "accent-blue", mark: "C" },
    { name: "P&G", accent: "accent-blue", mark: "P" },
    { name: "Uber", accent: "accent-green", mark: "U" },
    { name: "Siemens", accent: "accent-green", mark: "Si" },
    { name: "Lenovo", accent: "accent-red", mark: "L" },
    { name: "Visa", accent: "accent-blue", mark: "V" },
    { name: "Netflix", accent: "accent-red", mark: "N" },
    { name: "Sony", accent: "accent-blue", mark: "So" },
    { name: "HDFC Bank", accent: "accent-blue", mark: "HB" },
    { name: "Coca-Cola", accent: "accent-red", mark: "CC" },
    { name: "Nike", accent: "accent-green", mark: "NK" },
  ];

  const highlights = [
    { label: "Enterprise Accounts", value: "18" },
    { label: "Active CSOs", value: "6" },
    { label: "At Risk", value: "3" },
    { label: "Avg SLA", value: "99.2%" },
  ];

  return (
    <div className="page-content customers-dashboard">
      <Breadcrumbs
        items={[
          { label: "Home", href: "/" },
          { label: "Customers" },
        ]}
      />
      <div className="customers-hero">
        <div>
          <h2>Customers Dashboard</h2>
          <p className="muted-text">15 enterprise accounts · Click a customer to view their incident history</p>
        </div>
      </div>

      <div className="customers-strip">
        {highlights.map((item) => (
          <div className="customers-strip-card" key={item.label}>
            <div className="strip-value">{item.value}</div>
            <div className="strip-label">{item.label}</div>
          </div>
        ))}
      </div>

      <div className="customers-toolbar">
        <div className="customers-search">
          <input className="search-input" placeholder="Search customers..." />
        </div>
        <div className="customers-note">
          Hover to reveal the account name. Click to open details.
        </div>
      </div>

      <div className="customers-grid">
        {customers.map((customer, index) => (
          <button
            key={customer.name}
            type="button"
            className={`customer-card ${customer.accent}`}
            style={{ animationDelay: `${index * 40}ms` }}
            onClick={() => navigate(`/customer/${encodeURIComponent(customer.name)}`)}
            aria-label={customer.name}
          >
            <span className={`customer-logo-tile ${customer.accent}`}>{customer.mark}</span>
            <span className="customer-dot" />
            <span className="customer-name-tip">{customer.name}</span>
          </button>
        ))}
      </div>

      <div className="customers-footer-mark">
        <span className="sprinklr-mark" />
        sprinklr
      </div>
    </div>
  );
}