import { useRef, useState, useMemo, useEffect } from "react";
import type { MultiSelectProps } from "../types/form";

export default function MultiSelect({ label, options, values, onChange, placeholder }: MultiSelectProps) {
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
