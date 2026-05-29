import { IncidentSeverity } from "../../../types/incident";

const severityOptions: { value: IncidentSeverity; label: string }[] = [
  { value: "SEV1", label: "SEV1 — Critical" },
  { value: "SEV2", label: "SEV2 — High" },
  { value: "SEV3", label: "SEV3 — Medium" },
  { value: "SEV4", label: "SEV4 — Low" },
];

type SeveritySelectorProps = {
  value: IncidentSeverity;
  onChange: (value: IncidentSeverity) => void;
  disabled?: boolean;
};

export default function SeveritySelector({ value, onChange, disabled }: SeveritySelectorProps) {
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
          <option key={opt.value} value={opt.value}>
            {opt.label}
          </option>
        ))}
      </select>
    </div>
  );
}
