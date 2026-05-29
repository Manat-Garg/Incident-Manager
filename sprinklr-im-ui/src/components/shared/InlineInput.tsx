import { ChangeEvent } from "react";

type InlineInputProps = {
  placeholder?: string;
  value: string;
  onChange: (value: string) => void;
  onSubmit?: () => void;
  buttonLabel?: string;
  className?: string;
};

export default function InlineInput({
  placeholder,
  value,
  onChange,
  onSubmit,
  buttonLabel = "Add",
  className = "",
}: InlineInputProps) {
  return (
    <div className={`action-row ${className}`}>
      <input
        className="search-input"
        placeholder={placeholder}
        value={value}
        onChange={(event: ChangeEvent<HTMLInputElement>) => onChange(event.target.value)}
      />
      {onSubmit ? (
        <button className="topbar-button" type="button" onClick={onSubmit}>
          {buttonLabel}
        </button>
      ) : null}
    </div>
  );
}
