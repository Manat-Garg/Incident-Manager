import { SelectOption } from "../../incident-form/hooks/useFormOptions";

type ServiceSelectorProps = {
  value: string;
  onChange: (value: string) => void;
  options: SelectOption[];
  error?: string;
  disabled?: boolean;
};

export default function ServiceSelector({ value, onChange, options, error, disabled }: ServiceSelectorProps) {
  return (
    <div className="qic-field">
      <label htmlFor="service" className="qic-label">
        Service <span className="qic-required">*</span>
      </label>
      <select
        id="service"
        className={`qic-select ${error ? "qic-select-error" : ""}`}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        disabled={disabled}
      >
        <option value="">Select affected service...</option>
        {options.map((opt) => (
          <option key={opt.key} value={opt.key}>
            {opt.label}
          </option>
        ))}
      </select>
      {error ? <span className="qic-inline-error">{error}</span> : null}
    </div>
  );
}
