import { useRef, useState, useMemo, useEffect } from "react";
import type { MultiSelectProps } from "../types/form";

// Options that mean "nothing applies" — selecting one clears all others,
// and selecting any real option clears these.
const EXCLUSIVE_NONE = new Set(["none", "no customer impact"]);

function isExclusiveNone(option: string): boolean {
  return EXCLUSIVE_NONE.has(option.trim().toLowerCase());
}

export default function MultiSelect({ label, options, values, onChange, placeholder }: MultiSelectProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const searchRef = useRef<HTMLInputElement | null>(null);
  const [isOpen, setIsOpen] = useState(false);
  const [query, setQuery] = useState("");

  const filteredOptions = useMemo(() => {
    const term = query.trim().toLowerCase();
    if (!term) return options;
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

  useEffect(() => {
    if (isOpen) {
      setQuery("");
      const id = window.setTimeout(() => searchRef.current?.focus(), 20);
      return () => window.clearTimeout(id);
    }
  }, [isOpen]);

  function toggleOption(option: string) {
    // Deselect
    if (values.includes(option)) {
      onChange(values.filter((value) => value !== option));
      return;
    }
    // Select an exclusive "none" option → it becomes the only selection.
    if (isExclusiveNone(option)) {
      onChange([option]);
      return;
    }
    // Select a real option → drop any exclusive "none" options first.
    const cleaned = values.filter((value) => !isExclusiveNone(value));
    onChange([...cleaned, option]);
  }

  function removeValue(option: string) {
    onChange(values.filter((value) => value !== option));
  }

  return (
    <div className="multi-select" ref={containerRef}>
      <div
        className={`multi-select-control ${isOpen ? "open" : ""}`}
        onClick={() => setIsOpen((o) => !o)}
        role="button"
        tabIndex={0}
        aria-haspopup="listbox"
        aria-expanded={isOpen}
        onKeyDown={(event) => {
          if (event.key === "Enter" || event.key === " ") {
            event.preventDefault();
            setIsOpen((o) => !o);
          } else if (event.key === "Escape") {
            setIsOpen(false);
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
                  aria-label={`Remove ${value}`}
                  onClick={(event) => {
                    event.stopPropagation();
                    removeValue(value);
                  }}
                >
                  ×
                </button>
              </span>
            ))
          )}
        </div>
        <div className="multi-select-actions">
          {values.length ? (
            <button
              type="button"
              className="multi-select-clear"
              aria-label="Clear all"
              onClick={(event) => {
                event.stopPropagation();
                onChange([]);
              }}
            >
              ×
            </button>
          ) : null}
          <span className="multi-select-caret" />
        </div>
      </div>

      {isOpen ? (
        <div className="multi-select-menu" role="listbox" aria-multiselectable="true">
          <div className="multi-select-search-row">
            <input
              ref={searchRef}
              className="multi-select-search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder={`Search ${label.toLowerCase()}…`}
            />
          </div>
          <div className="multi-select-menu-header">All {label.toLowerCase()}</div>
          <div className="multi-select-list">
            {filteredOptions.length === 0 ? (
              <div className="multi-select-empty">No results</div>
            ) : (
              filteredOptions.map((option) => {
                const checked = values.includes(option);
                return (
                  <button
                    key={option}
                    type="button"
                    role="option"
                    aria-selected={checked}
                    className={`multi-select-option ${checked ? "selected" : ""}`}
                    onClick={() => toggleOption(option)}
                  >
                    <span className={`multi-select-check ${checked ? "checked" : ""}`} aria-hidden="true">
                      {checked ? "✓" : ""}
                    </span>
                    <span className="multi-select-option-label">{option}</span>
                  </button>
                );
              })
            )}
          </div>
        </div>
      ) : null}
    </div>
  );
}
