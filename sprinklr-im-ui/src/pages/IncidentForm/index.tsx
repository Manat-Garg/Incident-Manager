import { useState, FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { IncidentSeverity } from "../../types/incident";
import { useFormOptions, SelectOption } from "../../features/incident-form/hooks/useFormOptions";
import { createIncident } from "../../api/endpoints/incidents";
import SeveritySelector from "../../features/quick-incident/components/SeveritySelector";
import "./IncidentForm.css";

type FormData = {
  title: string;
  severity: IncidentSeverity;
  service: string;
  team: string;
  description: string;
};

const initialFormData: FormData = {
  title: "",
  severity: "SEV2",
  service: "",
  team: "",
  description: "",
};

export default function IncidentFormPage() {
  const navigate = useNavigate();
  const { serviceOptions, teamOptions } = useFormOptions();
  const [form, setForm] = useState<FormData>(initialFormData);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  function updateField<K extends keyof FormData>(key: K, value: FormData[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
    setError(null);
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    setSuccess(null);

    if (!form.title.trim()) {
      setError("Title is required.");
      return;
    }
    if (!form.service) {
      setError("Service is required.");
      return;
    }
    if (!form.team) {
      setError("Team is required.");
      return;
    }

    setIsSubmitting(true);
    try {
      const created = await createIncident({
        title: form.title,
        description: form.description,
        severity: form.severity,
        service: form.service,
        workflow: { name: "default" },
        assignment: { team_id: form.team },
        bridge: { mode: "none" },
        important_urls: [],
        extended_details: {},
      });
      setSuccess(`Incident ${created.id} created successfully.`);
      setForm(initialFormData);
    } catch {
      setError("Failed to create incident. Please try again.");
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <div className="page-content">
      <header className="page-header">
        <div>
          <h1>Create Incident</h1>
          <p>Declare a new incident. Enrich details later from the incident detail page.</p>
        </div>
      </header>

      <form className="incident-form" onSubmit={handleSubmit}>
        <div className="incident-form-card">
          <h2>Basic Details</h2>

          <label>
            Title <span className="required">*</span>
            <input
              className="incident-form-input"
              value={form.title}
              onChange={(e) => updateField("title", e.target.value)}
              placeholder="Brief, descriptive incident title..."
              disabled={isSubmitting}
            />
          </label>

          <div className="incident-form-grid">
            <label>
              Severity <span className="required">*</span>
              <SeveritySelector
                value={form.severity}
                onChange={(val) => updateField("severity", val)}
                disabled={isSubmitting}
              />
            </label>

            <label>
              Service <span className="required">*</span>
              <select
                className="incident-form-select"
                value={form.service}
                onChange={(e) => updateField("service", e.target.value)}
                disabled={isSubmitting}
              >
                <option value="">Select affected service...</option>
                {serviceOptions.map((opt: SelectOption) => (
                  <option key={opt.key} value={opt.key}>{opt.label}</option>
                ))}
              </select>
            </label>

            <label>
              Team <span className="required">*</span>
              <select
                className="incident-form-select"
                value={form.team}
                onChange={(e) => updateField("team", e.target.value)}
                disabled={isSubmitting}
              >
                <option value="">Select owning team...</option>
                {teamOptions.map((opt: SelectOption) => (
                  <option key={opt.key} value={opt.key}>{opt.label}</option>
                ))}
              </select>
            </label>
          </div>

          <label>
            Description
            <textarea
              className="incident-form-textarea"
              value={form.description}
              onChange={(e) => updateField("description", e.target.value)}
              placeholder="Optional: brief context or impact..."
              disabled={isSubmitting}
              rows={3}
            />
          </label>
        </div>

        {error && <div className="incident-form-error">{error}</div>}
        {success && <div className="incident-form-success">{success}</div>}

        <div className="incident-form-actions">
          <button
            className="incident-form-btn ghost"
            type="button"
            onClick={() => navigate(-1)}
            disabled={isSubmitting}
          >
            Cancel
          </button>
          <button
            className="incident-form-btn primary"
            type="submit"
            disabled={isSubmitting}
          >
            {isSubmitting ? "Creating..." : "Create Incident"}
          </button>
        </div>
      </form>
    </div>
  );
}
