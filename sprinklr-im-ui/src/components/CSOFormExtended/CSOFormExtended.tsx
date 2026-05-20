import { FormEvent, useEffect, useMemo, useRef, useState } from "react";
import type { ChangeEvent, DragEvent } from "react";
import { createIncident, getIncidents } from "../../services/incidents";
import { IncidentSeverity } from "../../types/incident";
import "./CSOFormExtended.css";

type BridgeMode = "none" | "create" | "existing";

type FormState = {
  title: string;
  severity: IncidentSeverity;
  timeToDetect: string;
  service: string;
  team: string;
  bridgeMode: BridgeMode;
  bridgeId: string;
  customer: string;
  stakeholders: string;
  description: string;
  importantUrls: string[];
  functionalSolutions: string[]
  causes: string[]
  components: string[]
  regions: string[]
};
const initialFormState: FormState = {
  title: "",
  severity: "SEV2",
  timeToDetect: "",
  service: "",
  team: "",
  bridgeMode: "none",
  bridgeId: "",
  customer: "",
  stakeholders: "",
  description: "",
  importantUrls: [],
  functionalSolutions: [],
  causes: [],
  components: [],
  regions: []
};

const serviceOptions = ["Dashboard", "Public API", "Messaging", "Ads", "Billing"];
const teamOptions = [
  "Platform Ops",
  "API Reliability",
  "Messaging SRE",
  "Billing On-Call",
];
const existingBridges = [
  { id: "br-123", name: "INC-1023 Bridge" },
  { id: "br-456", name: "Payments Sev1 Bridge" },
  { id: "br-789", name: "API Outage Bridge" },
];
const customerOptions = ["Acme Retail", "Global Corp", "Northwind", "Contoso"];
const extendedCustomerOptions = [
  "No customer impact",
  "Acme Retail",
  "Global Corp",
  "Northwind",
  "Contoso",
  "Globex",
  "Initech",
];
const stakeholderOptions = [
  "SRE On-Call",
  "Incident Commander",
  "Product Owner",
  "Customer Success",
];

const solutionOptions = [
  "Advertising",
  "Advocacy",
  "AI",
  "Benchmarking",
  "Certificates",
  "CFM",
  "CXM",
  "CXMW - (HDFC CRM)",
  "Display",
  "Distributed",
  "Elastic-Search",
  "Engagement",
  "Hyperspace Design System",
  "Implementation",
  "Incubation/Platform",
  "Integrations",
  "Intuition",
  "IT Team",
  "ITOPS",
  "Kubernetes",
  "Marketing",
  "Mobile",
  "Mongo",
  "Partner-Creation",
  "Partner-Deletion",
  "Platform",
  "RED",
  "Research",
  "Security",
  "Self Serve",
  "SES/Sendgrid",
  "Voice Telephony",
];
const causeOptions = [
  "Dev Issue",
  "Infra Issue",
  "Config Issue",
  "Alert missing",
  "Channel",
  "API",
  "Ozontel Issue",
  "Noc",
  "Release Issue",
  "ML",
  "Google",
  "SBC-Client",
  "Signal Wire",
  "Twillio Issue",
  "Client",
  "External API",
  "Meta Side Issue",
  "Twitter Channel Issue",
  "Infra issue GCP",
  "DevOps",
  "Code Issue",
  "Voiceconnect",
  "Open Internet",
  "Infra Issue - ML",
];
const environmentOptions = [
  "all",
  "azrqa",
  "ba-prod",
  "ba-staging",
  "dev",
  "gsdev",
  "gsprod",
  "hbl",
  "hbl-prod",
  "hbl-uat",
  "hdfc-cxm-prod",
  "hdfc-cxm-uat",
  "nba-perf",
  "nba-prod",
  "nba-qa",
  "nqa",
  "postano-prod",
  "postano-qa",
  "prod-oh",
  "prod-or",
  "prod0",
  "prod1",
  "prod10",
  "prod11",
  "prod12",
  "prod13",
  "prod15",
  "prod16",
  "prod17",
  "Prod18",
  "prod2",
  "prod2-ia",
  "prod3",
  "prod3-nl",
  "prod4",
  "prod5",
  "prod6",
  "prod7",
  "prod8",
  "prod8-ia",
  "prod9",
  "Prod19",
  "Prod21",
  "Prod24",
  "qa-apple",
  "qa-blueberry",
  "qa4",
  "qa5",
  "qa6",
  "staging",
  "staging-or",
  "SPR-UAT",
];
const regionOptions = ["US", "EUROPE", "AP", "MIDDLE EAST"];
const sourceOptions = ["NONE", "MONITORING", "CUSTOMER TICKET", "REPORTED BY SPRINKLR"];
const componentOptions = [
  "Reporting",
  "ACW",
  "Advocacy",
  "Agent Console",
  "Agent Status",
  "AI",
  "All",
  "API",
  "API and Guided Paths",
  "ASR & Voice",
  "Assignment",
  "Assignment and Macros",
  "Benchmarking (Listening)",
  "Bot",
  "Bots",
  "Care agents",
  "Case Creation",
  "Case Reporting",
  "Channel",
  "Community",
  "console",
  "Core Reporting",
  "Core Reporting and Listening ...",
  "Deflection API",
  "Distributed",
  "Email",
  "Email and Assignment",
  "Engagement",
  "Export Issue",
  "External case sync",
  "Integrations (Salesforce)",
  "Intent",
  "Intents",
  "IVR",
  "JF",
  "KB",
  "Link-In-Bio",
  "Live Chat",
  "Live Chat and Assignment",
  "Live Chat, Bots, Assignment",
  "Load Balancer Issue",
  "Login Issue - Governance",
  "Login/Platform",
  "ML",
  "OCR",
  "Persona",
  "Platform",
  "Platform (Login)",
  "Platform down",
];

type MultiSelectProps = {
  label: string;
  options: string[];
  values: string[];
  onChange: (next: string[]) => void;
  placeholder?: string;
};

function MultiSelect({ label, options, values, onChange, placeholder }: MultiSelectProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const [isOpen, setIsOpen] = useState(false);
  const [query, setQuery] = useState("");

  const filteredOptions = useMemo(() => {
    const term = query.trim().toLowerCase();
    if (!term) {
      return options;
    }
    return options.filter((option) => option.toLowerCase().includes(term));
  }, [options, query]);

  useEffect(() => {
    function handleOutsideClick(event: MouseEvent) {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setIsOpen(false);
      }
    }

    document.addEventListener("mousedown", handleOutsideClick);
    return () => document.removeEventListener("mousedown", handleOutsideClick);
  }, []);

  function toggleOption(option: string) {
    if (values.includes(option)) {
      onChange(values.filter((value) => value !== option));
      return;
    }
    onChange([...values, option]);
  }

  function removeValue(option: string) {
    onChange(values.filter((value) => value !== option));
  }

  return (
    <div className="multi-select" ref={containerRef}>
      <label>{label}</label>
      <div
        className={`multi-select-control ${isOpen ? "open" : ""}`}
        onClick={() => setIsOpen(true)}
        role="button"
        tabIndex={0}
        onKeyDown={(event) => {
          if (event.key === "Enter" || event.key === " ") {
            event.preventDefault();
            setIsOpen(true);
          }
        }}
      >
        <div className="multi-select-chips">
          {values.length === 0 ? (
            <span className="multi-select-placeholder">{placeholder ?? "Select..."}</span>
          ) : (
            values.map((value) => (
              <span className="multi-select-chip" key={value}>
                {value}
                <button
                  type="button"
                  className="multi-select-remove"
                  onClick={(event) => {
                    event.stopPropagation();
                    removeValue(value);
                  }}
                >
                  x
                </button>
              </span>
            ))
          )}
          <input
            className="multi-select-input"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            onFocus={() => setIsOpen(true)}
            placeholder={values.length ? "" : ""}
          />
        </div>
        <div className="multi-select-actions">
          {values.length ? (
            <button
              type="button"
              className="multi-select-clear"
              onClick={(event) => {
                event.stopPropagation();
                onChange([]);
              }}
            >
              x
            </button>
          ) : null}
          <span className="multi-select-caret" />
        </div>
      </div>
      {isOpen ? (
        <div className="multi-select-menu">
          {filteredOptions.length === 0 ? (
            <div className="multi-select-empty">No results</div>
          ) : (
            filteredOptions.map((option) => (
              <button
                key={option}
                type="button"
                className={`multi-select-option ${values.includes(option) ? "selected" : ""}`}
                onClick={() => toggleOption(option)}
              >
                <span className="multi-select-check">{values.includes(option) ? "x" : ""}</span>
                <span>{option}</span>
              </button>
            ))
          )}
        </div>
      ) : null}
    </div>
  );
}

export default function CSOFormExtended() {
  const [form, setForm] = useState<FormState>(initialFormState);
  const [isSaving, setIsSaving] = useState(false);
  const [success, setSuccess] = useState<string | null>(null);
  const [assignee, setAssignee] = useState("");
  const [functionalSolution, setFunctionalSolution] = useState<string[]>([]);
  const [cause, setCause] = useState<string[]>([]);
  const [customerSelections, setCustomerSelections] = useState<string[]>([]);
  const [impactedEnvs, setImpactedEnvs] = useState<string[]>([]);
  const [regions, setRegions] = useState<string[]>([]);
  const [sources, setSources] = useState<string[]>([]);
  const [components, setComponents] = useState<string[]>([]);
  const [attachmentFiles, setAttachmentFiles] = useState<File[]>([]);

  function updateField<K extends keyof FormState>(key: K, value: FormState[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  function handleCustomerSelection(next: string[]) {
    if (next.includes("No customer impact") && next.length > 1) {
      setCustomerSelections(next.filter((value) => value !== "No customer impact"));
      return;
    }
    if (next.includes("No customer impact")) {
      setCustomerSelections(["No customer impact"]);
      return;
    }
    setCustomerSelections(next);
  }

  function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
    const files = Array.from(event.target.files ?? []);
    if (files.length) {
      setAttachmentFiles((prev) => [...prev, ...files]);
    }
  }

  function handleDrop(event: DragEvent<HTMLDivElement>) {
    event.preventDefault();
    const files = Array.from(event.dataTransfer.files ?? []);
    if (files.length) {
      setAttachmentFiles((prev) => [...prev, ...files]);
    }
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSuccess(null);

    if (!form.title.trim()) {
      setSuccess(null);
      return;
    }

    if (!form.service.trim() || !form.team.trim()) {
      setSuccess(null);
      return;
    }

    setIsSaving(true);
    try {
      const created = await createIncident({
        title: form.title,
        description: form.description,
        severity: form.severity,

        service: form.service,

        workflow: {
          name: "default",
        },

        customer: form.customer
          ? {
            customer_id: form.customer,
          }
          : undefined,

        assignment: {
          team_id: form.team,
          incident_commander: assignee || undefined,
        },

        bridge:
          form.bridgeMode !== "none"
            ? {
              provider: "teams",
              mode: form.bridgeMode,
              bridge_id:
                form.bridgeMode === "existing"
                  ? form.bridgeId
                  : undefined,
              name:
                form.bridgeMode === "create"
                  ? `${form.severity} War Room`
                  : undefined,
            }
            : undefined,

        important_urls: form.importantUrls.filter(Boolean),

        extended_details: {
          assignee: assignee || undefined,

          functional_solutions: functionalSolution,

          causes: cause,

          customers: customerSelections,

          impacted_environments: impactedEnvs,

          regions: regions,

          source_of_requests: sources,

          components: components,

          attachments: attachmentFiles.map((file) => ({
            name: file.name,

            // temporary placeholder until upload API exists
            url: `https://storage.company.com/${file.name}`,
          })),

          additional_notes: form.description,
        },

        time_to_detect: form.timeToDetect || undefined,
      });

      let incidentCountText = "";
      try {
        const allIncidents = await getIncidents();
        incidentCountText = ` Current incident count: ${allIncidents.length}.`;
      } catch {
        incidentCountText = "";
      }

      setSuccess(`Created ${created.id}. Synced with IM-core.${incidentCountText}`);
      setForm(initialFormState);
      setAssignee("");
      setFunctionalSolution([]);
      setCause([]);
      setCustomerSelections([]);
      setImpactedEnvs([]);
      setRegions([]);
      setSources([]);
      setComponents([]);
      setAttachmentFiles([]);
    } catch {
      setSuccess(null);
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

        <label>
          Description
          <textarea
            value={form.description}
            onChange={(event) => updateField("description", event.target.value)}
            placeholder="Describe the incident, impact, and initial assessment..."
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
              <option value="SEV1">SEV1 - Critical</option>
              <option value="SEV2">SEV2 - High</option>
              <option value="SEV3">SEV3 - Medium</option>
              <option value="SEV4">SEV4 - Low</option>
            </select>
          </label>

          <label>
            Time to Detect (Date & Time)
            <input
              type="datetime-local"
              step={1}
              value={form.timeToDetect}
              onChange={(event) => updateField("timeToDetect", event.target.value)}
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
            Bridge Option
            <select
              value={form.bridgeMode}
              onChange={(e) => {
                updateField("bridgeMode", e.target.value as BridgeMode);
                updateField("bridgeId", "");
              }}
            >
              <option value="none">No bridge</option>
              <option value="create">Create new bridge</option>
              <option value="existing">Use existing bridge</option>
            </select>
          </label>
          {form.bridgeMode === "existing" && (
            <label>
              Existing Bridge
              <select
                value={form.bridgeId}
                onChange={(e) => updateField("bridgeId", e.target.value)}
              >
                <option value="">Select bridge...</option>
                {existingBridges.map((bridge) => (
                  <option key={bridge.id} value={bridge.id}>
                    {bridge.name} ({bridge.id})
                  </option>
                ))}
              </select>
            </label>
          )}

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
        <h2>Stakeholders</h2>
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
        </div>
      </section>
      <section className="cso-card">
        <h2>USEFUL LINKS</h2>
        <div className="cso-grid-two">
          <label>
            Useful Links
            <div className="url-list">
              {form.importantUrls.map((url, index) => (
                <div key={index} className="url-row">
                  <input
                    value={url}
                    placeholder="https://..."
                    onChange={(e) => {
                      const updated = [...form.importantUrls];
                      updated[index] = e.target.value;
                      updateField("importantUrls", updated);
                    }}
                  />
                  <button
                    type="button"
                    className="cso-btn-muted"
                    onClick={() =>
                      updateField(
                        "importantUrls",
                        form.importantUrls.filter((_, i) => i !== index)
                      )
                    }
                  >
                    Remove
                  </button>
                </div>
              ))}
              <button
                type="button"
                className="cso-btn-muted"
                onClick={() =>
                  updateField("importantUrls", [...form.importantUrls, ""])
                }
              >
                + Add Link
              </button>
            </div>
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
            <input
              className="search-input"
              placeholder="Assign to"
              value={assignee}
              onChange={(event) => setAssignee(event.target.value)}
            />
          </div>
          <MultiSelect
            label="Functional Solution"
            options={solutionOptions}
            values={functionalSolution}
            onChange={setFunctionalSolution}
            placeholder="Select functional solutions"
          />
          <MultiSelect
            label="Cause"
            options={causeOptions}
            values={cause}
            onChange={setCause}
            placeholder="Select causes"
          />
          <div className="detail-field">
            <MultiSelect
              label="Customer/s"
              options={extendedCustomerOptions}
              values={customerSelections}
              onChange={handleCustomerSelection}
              placeholder="Select customers"
            />
            <div className="helper-text">Select multiple or choose No customer impact.</div>
          </div>
          <MultiSelect
            label="Impacted Environment/s"
            options={environmentOptions}
            values={impactedEnvs}
            onChange={setImpactedEnvs}
            placeholder="Select environments"
          />
          <MultiSelect
            label="Region"
            options={regionOptions}
            values={regions}
            onChange={setRegions}
            placeholder="Select regions"
          />
          <MultiSelect
            label="Source of Request"
            options={sourceOptions}
            values={sources}
            onChange={setSources}
            placeholder="Select sources"
          />
          <MultiSelect
            label="Components"
            options={componentOptions}
            values={components}
            onChange={setComponents}
            placeholder="Select components"
          />
        </div>
        <div className="attachments-grid">
          <div>
            <label>Attachments</label>
            <div
              className="cso-attachment-dropzone"
              onDrop={handleDrop}
              onDragOver={(event) => event.preventDefault()}
            >
              <strong>Drag & drop files</strong>
              <span className="muted-text">or browse to upload multiple files</span>
              <input type="file" multiple onChange={handleFileChange} />
            </div>
            {attachmentFiles.length ? (
              <ul className="file-list">
                {attachmentFiles.map((file, index) => (
                  <li key={`${file.name}-${index}`}>{file.name}</li>
                ))}
              </ul>
            ) : (
              <div className="muted-text">No files attached yet.</div>
            )}
          </div>
        </div>
      </section>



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
