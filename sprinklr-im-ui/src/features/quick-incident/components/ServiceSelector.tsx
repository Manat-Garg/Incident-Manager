type ServiceSelectorProps = {
  value: string;
  onChange: (value: string) => void;
  options: string[];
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
        {options.map((service) => (
          <option key={service} value={service}>
            {service}
          </option>
        ))}
      </select>
      {error ? <span className="qic-inline-error">{error}</span> : null}
    </div>
  );
}
