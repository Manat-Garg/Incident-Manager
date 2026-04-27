import { FormEvent, useState } from "react";
import { createIncident, getIncidents } from "../../services /incidents";
import { IncidentSeverity } from "../../types/incident";
import "./CSOFormExtended.css";

type FormState = {
  title: string;
  severity: IncidentSeverity;
  timeToDetect: string;
  service: string;
  team: string;
  bridgeType: string;
  customer: string;
  stakeholders: string;
  description: string;
};

const initialFormState: FormState = {
  title: "",
  severity: "P2",
  timeToDetect: "",
  service: "",
  team: "",
  bridgeType: "",
  customer: "",
  stakeholders: "",
  description: "",
};

const serviceOptions = ["Dashboard", "Public API", "Messaging", "Ads", "Billing"];
const teamOptions = [
  "Platform Ops",
  "API Reliability",
  "Messaging SRE",
  "Billing On-Call",
];
const bridgeOptions = ["Zoom Bridge", "Google Meet", "Teams", "Dial-in"];
const customerOptions = ["Acme Retail", "Global Corp", "Northwind", "Contoso"];
const stakeholderOptions = [
  "SRE On-Call",
  "Incident Commander",
  "Product Owner",
  "Customer Success",
];

const priorityOptions = ["Major", "Critical", "Minor"];
const solutionOptions = ["Care", "Fix", "Monitor"];
const causeOptions = ["Client", "Server", "Network"];
const yesNoOptions = ["Yes", "No"];
const rcaOptions = ["None", "In Progress", "Completed"];
const externalRcaOptions = ["Add option", "Required", "Not Required"];
const cspOptions = ["AWS", "Azure", "GCP"];
const severityOptions = ["Sev0" , "Sev1", "Sev2", "Sev3"];
const csoCausedOptions = ["External", "Internal"];
const sourceOptions = ["Monitoring", "Customer", "Support"];
const alertStatusOptions = ["Triggered", "Resolved", "Suppressed"];
const customerImpactOptions = ["Add option", "Low", "High"];
const componentOptions = ["Voice", "Messaging", "Routing"];

export default function CSOFormExtended() {
  const [form, setForm] = useState<FormState>(initialFormState);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  function updateField<K extends keyof FormState>(key: K, value: FormState[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    setSuccess(null);

    if (!form.title.trim()) {
      setError("Title is required.");
      return;
    }

    if (!form.service.trim() || !form.team.trim()) {
      setError("Service and team are required to create a CSO.");
      return;
    }

    setIsSaving(true);
    try {
      const created = await createIncident({
        title: form.title,
        severity: form.severity,
        timeToDetect: form.timeToDetect,
        service: form.service,
        team: form.team,
        bridgeType: form.bridgeType,
        customer: form.customer,
        stakeholders: form.stakeholders,
        description: form.description,
      });

      const allIncidents = await getIncidents();
      setSuccess(
        `Created ${created.id}. Synced with IM-core. Current incident count: ${allIncidents.length}.`
      );
      setForm(initialFormState);
    } catch {
      setError("Could not create incident. Please try again.");
    } finally {
      setIsSaving(false);
    }
  }

  return (
    <form className="cso-form" onSubmit={handleSubmit}>
      <section className="cso-card">
        <h2>Incident Details</h2>
        <label>
          Title *
          <input
            value={form.title}
            onChange={(event) => updateField("title", event.target.value)}
            placeholder="Brief, descriptive incident title..."
          />
        </label>

        <div className="cso-grid-two">
          <label>
            Severity *
            <select
              value={form.severity}
              onChange={(event) =>
                updateField("severity", event.target.value as IncidentSeverity)
              }
            >
              <option value="P0">P0 - Critical</option>
              <option value="P1">P1 - High</option>
              <option value="P2">P2 - Medium</option>
              <option value="P3">P3 - Low</option>
              <option value="P4">P4 - Informational</option>
            </select>
          </label>

          <label>
            Time to Detect
            <input
              value={form.timeToDetect}
              onChange={(event) => updateField("timeToDetect", event.target.value)}
              placeholder="e.g. 5m 30s"
            />
          </label>
        </div>
      </section>

      <section className="cso-card">
        <h2>Affected Service & Team</h2>
        <div className="cso-grid-two">
          <label>
            Service *
            <select
              value={form.service}
              onChange={(event) => updateField("service", event.target.value)}
            >
              <option value="">Select affected service...</option>
              {serviceOptions.map((service) => (
                <option key={service} value={service}>
                  {service}
                </option>
              ))}
            </select>
          </label>

          <label>
            Team *
            <select
              value={form.team}
              onChange={(event) => updateField("team", event.target.value)}
            >
              <option value="">Select owning/on-call team...</option>
              {teamOptions.map((team) => (
                <option key={team} value={team}>
                  {team}
                </option>
              ))}
            </select>
          </label>
        </div>
      </section>

      <section className="cso-card">
        <h2>Bridge & Customer</h2>
        <div className="cso-grid-two">
          <label>
            Bridge
            <select
              value={form.bridgeType}
              onChange={(event) => updateField("bridgeType", event.target.value)}
            >
              <option value="">Select bridge type...</option>
              {bridgeOptions.map((bridge) => (
                <option key={bridge} value={bridge}>
                  {bridge}
                </option>
              ))}
            </select>
          </label>

          <label>
            Affected Customer
            <select
              value={form.customer}
              onChange={(event) => updateField("customer", event.target.value)}
            >
              <option value="">Select affected customer...</option>
              {customerOptions.map((customer) => (
                <option key={customer} value={customer}>
                  {customer}
                </option>
              ))}
            </select>
          </label>
        </div>
      </section>

      <section className="cso-card">
        <h2>Stakeholders & Description</h2>
        <div className="cso-grid-two">
          <label>
            Stakeholders
            <select
              value={form.stakeholders}
              onChange={(event) => updateField("stakeholders", event.target.value)}
            >
              <option value="">Add people...</option>
              {stakeholderOptions.map((stakeholder) => (
                <option key={stakeholder} value={stakeholder}>
                  {stakeholder}
                </option>
              ))}
            </select>
          </label>

          <label>
            Description
            <textarea
              value={form.description}
              onChange={(event) => updateField("description", event.target.value)}
              placeholder="Describe the incident, impact, and initial assessment..."
            />
          </label>
        </div>
      </section>

      <section className="cso-card cso-details-card">
        <div className="table-header">
          <h2>Extended Incident Details</h2>
          <div className="action-row">
            <button className="topbar-button primary" type="button">Save Draft</button>
          </div>
        </div>

        <div className="details-grid">
          <div className="detail-field">
            <label>Assignee</label>
            <input className="search-input" placeholder="Assign to me" />
          </div>
          <div className="detail-field">
            <label>Reporter</label>
            <input className="search-input" placeholder="Add reporter" />
          </div>
          <div className="detail-field">
            <label>Due date</label>
            <input className="search-input" defaultValue="Apr 14, 2026" />
          </div>
          <div className="detail-field">
            <label>Priority</label>
            <select className="search-input" defaultValue="Major">
              {priorityOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Functional Solution</label>
            <select className="search-input" defaultValue="Care">
              {solutionOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Confluence URL</label>
            <input className="search-input" placeholder="Add URL" />
          </div>
          <div className="detail-field">
            <label>Date / Time Reported</label>
            <input className="search-input" defaultValue="Apr 09, 2026 at 8:26 PM" />
          </div>
          <div className="detail-field">
            <label>Date / Time Closed</label>
            <input className="search-input" defaultValue="Apr 09, 2026 at 8:33 PM" />
          </div>
          <div className="detail-field">
            <label>Time to Detection</label>
            <input className="search-input" defaultValue="1" />
          </div>
          <div className="detail-field">
            <label>Cause</label>
            <select className="search-input" defaultValue="Client">
              {causeOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>1st Drill Down</label>
            <input className="search-input" placeholder="Add text" />
          </div>
          <div className="detail-field">
            <label>2nd Drill Down</label>
            <input className="search-input" placeholder="Add text" />
          </div>
          <div className="detail-field">
            <label>3rd Drill Down</label>
            <input className="search-input" placeholder="Add text" />
          </div>
          <div className="detail-field">
            <label>Customer/s</label>
            <input className="search-input" defaultValue="Samsung Electronics Co., Ltd." />
          </div>
          <div className="detail-field">
            <label>All Customers Impacted</label>
            <select className="search-input" defaultValue="No">
              {yesNoOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Impacted Environment/s</label>
            <input className="search-input" defaultValue="prod" />
          </div>
          <div className="detail-field">
            <label>Time Spent</label>
            <input className="search-input" defaultValue="7" />
          </div>
          <div className="detail-field">
            <label>Parent Category</label>
            <input className="search-input" defaultValue="Channel Side" />
          </div>
          <div className="detail-field">
            <label>Requires RCA</label>
            <select className="search-input" defaultValue="No">
              {yesNoOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>RCA Completed</label>
            <select className="search-input" defaultValue="None">
              {rcaOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>RCA Closure Time</label>
            <input className="search-input" placeholder="Add date" />
          </div>
          <div className="detail-field">
            <label>External Facing RCA</label>
            <select className="search-input" defaultValue="Add option">
              {externalRcaOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Type of CSP</label>
            <select className="search-input" defaultValue="AWS">
              {cspOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Region</label>
            <input className="search-input" defaultValue="US" />
          </div>
          <div className="detail-field">
            <label>Country</label>
            <input className="search-input" defaultValue="USA" />
          </div>
          <div className="detail-field">
            <label>Severity</label>
            <select className="search-input" defaultValue="Sev2">
              {severityOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>CSO Caused</label>
            <select className="search-input" defaultValue="External">
              {csoCausedOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Self-Inflicted Downtime</label>
            <select className="search-input" defaultValue="No">
              {yesNoOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Platform Downtime</label>
            <select className="search-input" defaultValue="Yes">
              {yesNoOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Source of Request</label>
            <select className="search-input" defaultValue="Monitoring">
              {sourceOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Product</label>
            <div className="stacked-input">
              <input className="search-input" defaultValue="Service - Inbound Voice" />
              <input className="search-input" defaultValue="Service - Outbound Voice" />
            </div>
          </div>
          <div className="detail-field">
            <label>ProductOps Label</label>
            <div className="stacked-input">
              <input className="search-input" defaultValue="CCAAS_Business" />
              <input className="search-input" defaultValue="NO_CSO" />
            </div>
          </div>
          <div className="detail-field">
            <label>Alert Theme</label>
            <input className="search-input" defaultValue="SIP Disconnected" />
          </div>
          <div className="detail-field">
            <label>IssueGap Type</label>
            <select className="search-input" defaultValue="Add option">
              {externalRcaOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Reviewer/Dev Lead</label>
            <input className="search-input" defaultValue="None" />
          </div>
          <div className="detail-field">
            <label>AMI</label>
            <input className="search-input" placeholder="Add text" />
          </div>
          <div className="detail-field">
            <label>Dev Responsible</label>
            <input className="search-input" defaultValue="None" />
          </div>
          <div className="detail-field">
            <label>Alert Status</label>
            <select className="search-input" defaultValue="Triggered">
              {alertStatusOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Customer Impact</label>
            <select className="search-input" defaultValue="Add option">
              {customerImpactOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
          <div className="detail-field">
            <label>Components</label>
            <select className="search-input" defaultValue="Voice">
              {componentOptions.map((opt) => (
                <option key={opt}>{opt}</option>
              ))}
            </select>
          </div>
        </div>
      </section>

      <section className="cso-card">
        <h2>Attachments</h2>
        <div className="cso-attachment-dropzone">
          Drag and drop files here or browse to select files
        </div>
      </section>

      {error ? <p className="cso-feedback cso-feedback-error">{error}</p> : null}
      {success ? <p className="cso-feedback cso-feedback-success">{success}</p> : null}

      <footer className="cso-actions">
        <button className="cso-btn-muted" type="button">Dismiss</button>
        <button className="cso-btn-primary" type="submit" disabled={isSaving}>
          {isSaving ? "Creating..." : "Create Incident"}
        </button>
      </footer>
    </form>
  );
}
