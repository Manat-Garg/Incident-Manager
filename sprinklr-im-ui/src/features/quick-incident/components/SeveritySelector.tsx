import { IncidentSeverity } from "../../../types/incident";
import { useFormOptions } from "../../incident-form/hooks/useFormOptions";

type SeveritySelectorProps = {
  value: IncidentSeverity;
  onChange: (value: IncidentSeverity) => void;
  disabled?: boolean;
};

export default function SeveritySelector({ value, onChange, disabled }: SeveritySelectorProps) {
  const { severityOptions } = useFormOptions();

  return (
    <div className="qic-field">
      <label htmlFor="severity" className="qic-label">
        Severity <span className="qic-required">*</span>
      </label>
      <select
        id="severity"
        className="qic-select"
        value={value}
        onChange={(e) => onChange(e.target.value as IncidentSeverity)}
        disabled={disabled}
      >
        {severityOptions.map((opt) => (
          <option key={opt.key} value={opt.key}>
            {opt.label}
          </option>
        ))}
      </select>
    </div>
  );
}
