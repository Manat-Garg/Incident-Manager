import { useState, useRef, useEffect, FormEvent } from "react";
import { IncidentSeverity } from "../../../types/incident";
import { QuickIncidentFormData, FieldErrors, initialQuickFormData } from "../types";
import { SelectOption } from "../../incident-form/hooks/useFormOptions";
import SeveritySelector from "./SeveritySelector";
import ServiceSelector from "./ServiceSelector";
import TeamSelector from "./TeamSelector";
import Button from "../../../components/ui/Button";

type IncidentCreateFormProps = {
  onSubmit: (form: QuickIncidentFormData) => void;
  validate: (form: QuickIncidentFormData) => FieldErrors;
  serviceOptions: SelectOption[];
  teamOptions: SelectOption[];
  status: "idle" | "loading" | "success" | "error";
  error?: string | null;
};

export default function IncidentCreateForm({
  onSubmit,
  validate,
  serviceOptions,
  teamOptions,
  status,
  error,
}: IncidentCreateFormProps) {
  const [form, setForm] = useState<QuickIncidentFormData>(initialQuickFormData);
  const [errors, setErrors] = useState<FieldErrors>({});
  const titleRef = useRef<HTMLInputElement>(null);
  const isSubmitting = status === "loading";

  useEffect(() => {
    titleRef.current?.focus();
  }, []);

  function updateField<K extends keyof QuickIncidentFormData>(key: K, value: QuickIncidentFormData[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
    if (key in errors) {
      setErrors((prev) => {
        const next = { ...prev };
        delete (next as Record<string, unknown>)[key as string];
        return next;
      });
    }
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const validation = validate(form);
    setErrors(validation);
    if (Object.keys(validation).length === 0) {
      onSubmit(form);
    }
  }

  function handleKeyDown(event: React.KeyboardEvent<HTMLFormElement>) {
    if (event.key === "Enter" && !(event.target instanceof HTMLTextAreaElement)) {
      event.preventDefault();
      handleSubmit(event as unknown as FormEvent<HTMLFormElement>);
    }
  }

  return (
    <form onSubmit={handleSubmit} onKeyDown={handleKeyDown} className="qic-form" noValidate>
      <div className="qic-field">
        <label htmlFor="title" className="qic-label">
          Incident Title <span className="qic-required">*</span>
        </label>
        <input
          ref={titleRef}
          id="title"
          type="text"
          className={`qic-input ${errors.title ? "qic-input-error" : ""}`}
          placeholder="Brief, descriptive incident title..."
          value={form.title}
          onChange={(e) => updateField("title", e.target.value)}
          disabled={isSubmitting}
          autoComplete="off"
        />
        {errors.title ? <span className="qic-inline-error">{errors.title}</span> : null}
      </div>

      <div className="qic-row">
        <SeveritySelector
          value={form.severity}
          onChange={(val) => updateField("severity", val)}
          disabled={isSubmitting}
        />
        <ServiceSelector
          value={form.service}
          onChange={(val) => updateField("service", val)}
          options={serviceOptions}
          error={errors.service}
          disabled={isSubmitting}
        />
      </div>

      <div className="qic-field">
        <TeamSelector
          value={form.team}
          onChange={(val) => updateField("team", val)}
          options={teamOptions}
          error={errors.team}
          disabled={isSubmitting}
        />
      </div>

      <div className="qic-field">
        <label htmlFor="description" className="qic-label">
          Short Description
        </label>
        <textarea
          id="description"
          className="qic-textarea"
          placeholder="Optional: brief context or impact..."
          value={form.description}
          onChange={(e) => updateField("description", e.target.value)}
          disabled={isSubmitting}
          rows={2}
        />
      </div>

      {error ? <div className="qic-form-error">{error}</div> : null}

      <div className="qic-actions">
        <Button type="submit" variant="primary" disabled={isSubmitting} className="qic-submit-btn">
          {isSubmitting ? (
            <span className="qic-loading">
              <span className="qic-spinner" />
              Creating...
            </span>
          ) : (
            "Declare Incident"
          )}
        </Button>
      </div>
    </form>
  );
}
