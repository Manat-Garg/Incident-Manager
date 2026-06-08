import { SelectOption } from "../../incident-form/hooks/useFormOptions";

type TeamSelectorProps = {
  value: string;
  onChange: (value: string) => void;
  options: SelectOption[];
  error?: string;
  disabled?: boolean;
};

export default function TeamSelector({ value, onChange, options, error, disabled }: TeamSelectorProps) {
  return (
    <div className="qic-field">
      <label htmlFor="team" className="qic-label">
        Team <span className="qic-required">*</span>
      </label>
      <select
        id="team"
        className={`qic-select ${error ? "qic-select-error" : ""}`}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        disabled={disabled}
      >
        <option value="">Select owning team...</option>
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
