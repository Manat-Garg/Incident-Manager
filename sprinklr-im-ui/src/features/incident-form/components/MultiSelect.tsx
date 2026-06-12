import { useRef, useState, useMemo, useEffect, CSSProperties } from "react";
import type { MultiSelectProps } from "../types/form";

// Options that mean "nothing applies" — selecting one clears all others,
// and selecting any real option clears these.
const EXCLUSIVE_NONE = new Set(["none", "no customer impact"]);

function isExclusiveNone(option: string): boolean {
  return EXCLUSIVE_NONE.has(option.trim().toLowerCase());
}

// Inline styles so layout can't be broken by conflicting global CSS.
const styles: Record<string, CSSProperties> = {
  root: { position: "relative", width: "100%" },
  control: {
    display: "flex",
    alignItems: "center",
    justifyContent: "space-between",
    gap: 8,
    minHeight: 38,
    padding: "4px 8px 4px 10px",
    background: "#ffffff",
    border: "1px solid #E0E0E0",
    borderRadius: 8,
    cursor: "pointer",
    boxSizing: "border-box",
  },
  controlOpen: { borderColor: "#1976d2", boxShadow: "0 0 0 3px rgba(25,118,210,0.12)" },
  chips: { display: "flex", flexWrap: "wrap", alignItems: "center", gap: 6, flex: 1, minWidth: 0 },
  placeholder: { color: "#9ca3af", fontSize: 14, lineHeight: "28px" },
  chip: {
    display: "inline-flex",
    alignItems: "center",
    gap: 6,
    padding: "2px 4px 2px 10px",
    background: "#E8F0FE",
    color: "#1967d2",
    border: "1px solid #d2e3fc",
    borderRadius: 4,
    fontSize: 13,
    fontWeight: 500,
    lineHeight: 1.4,
    whiteSpace: "nowrap",
  },
  chipRemove: {
    display: "inline-flex",
    alignItems: "center",
    justifyContent: "center",
    width: 16,
    height: 16,
    padding: 0,
    background: "transparent",
    border: "none",
    borderRadius: 3,
    color: "#1967d2",
    fontSize: 14,
    lineHeight: 1,
    cursor: "pointer",
  },
  actions: { display: "flex", alignItems: "center", gap: 4, flexShrink: 0 },
  clear: {
    display: "inline-flex",
    alignItems: "center",
    justifyContent: "center",
    width: 20,
    height: 20,
    padding: 0,
    background: "transparent",
    border: "none",
    borderRadius: 4,
    color: "#6b7280",
    fontSize: 16,
    lineHeight: 1,
    cursor: "pointer",
  },
  caret: {
    width: 0,
    height: 0,
    borderLeft: "5px solid transparent",
    borderRight: "5px solid transparent",
    borderTop: "5px solid #9ca3af",
    marginRight: 4,
  },
  menu: {
    position: "absolute",
    top: "calc(100% + 4px)",
    left: 0,
    right: 0,
    zIndex: 1000,
    display: "flex",
    flexDirection: "column",
    maxHeight: 280,
    background: "#ffffff",
    border: "1px solid #E0E0E0",
    borderRadius: 10,
    boxShadow: "0 6px 20px rgba(0,0,0,0.14)",
    overflow: "hidden",
    boxSizing: "border-box",
  },
  searchRow: { padding: 8, borderBottom: "1px solid #f0f0f0", flexShrink: 0 },
  search: {
    width: "100%",
    boxSizing: "border-box",
    height: 32,
    padding: "4px 10px",
    border: "1px solid #1976d2",
    borderRadius: 6,
    outline: "none",
    fontSize: 14,
    color: "#1f2937",
    background: "#ffffff",
  },
  header: {
    padding: "8px 12px 4px",
    fontSize: 12,
    fontWeight: 600,
    color: "#6b7280",
    textTransform: "capitalize",
    flexShrink: 0,
  },
  list: { display: "block", flex: "1 1 auto", minHeight: 0, overflowY: "auto", padding: 4 },
  empty: { padding: "10px 12px", color: "#9ca3af", fontSize: 13 },
  optionLabel: { flex: 1, minWidth: 0, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" },
};

const optionStyle = (selected: boolean, hovered: boolean): CSSProperties => ({
  display: "flex",
  alignItems: "center",
  gap: 10,
  width: "100%",
  padding: "9px 10px",
  background: selected || hovered ? "#f3f6fb" : "transparent",
  border: "none",
  borderLeft: `3px solid ${selected ? "#1976d2" : "transparent"}`,
  borderRadius: 4,
  textAlign: "left",
  fontSize: 14,
  fontWeight: selected ? 500 : 400,
  color: "#1f2937",
  cursor: "pointer",
  boxSizing: "border-box",
});

const checkStyle = (checked: boolean): CSSProperties => ({
  display: "inline-flex",
  alignItems: "center",
  justifyContent: "center",
  width: 18,
  height: 18,
  flexShrink: 0,
  border: `1.5px solid ${checked ? "#1976d2" : "#c4cad6"}`,
  borderRadius: 4,
  background: checked ? "#1976d2" : "#ffffff",
  color: "#ffffff",
  fontSize: 12,
  lineHeight: 1,
});

export default function MultiSelect({ label, options, values, onChange, placeholder }: MultiSelectProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const searchRef = useRef<HTMLInputElement | null>(null);
  const [isOpen, setIsOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [hovered, setHovered] = useState<string | null>(null);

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
    <div className="multi-select" ref={containerRef} style={styles.root}>
      <div
        className={`multi-select-control ${isOpen ? "open" : ""}`}
        style={{ ...styles.control, ...(isOpen ? styles.controlOpen : null) }}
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
        <div className="multi-select-chips" style={styles.chips}>
          {values.length === 0 ? (
            <span className="multi-select-placeholder" style={styles.placeholder}>
              {placeholder ?? "Select..."}
            </span>
          ) : (
            values.map((value) => (
              <span className="multi-select-chip" style={styles.chip} key={value}>
                {value}
                <button
                  type="button"
                  className="multi-select-remove"
                  style={styles.chipRemove}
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
        <div className="multi-select-actions" style={styles.actions}>
          {values.length ? (
            <button
              type="button"
              className="multi-select-clear"
              style={styles.clear}
              aria-label="Clear all"
              onClick={(event) => {
                event.stopPropagation();
                onChange([]);
              }}
            >
              ×
            </button>
          ) : null}
          <span className="multi-select-caret" style={styles.caret} />
        </div>
      </div>

      {isOpen ? (
        <div className="multi-select-menu" style={styles.menu} role="listbox" aria-multiselectable="true">
          <div className="multi-select-search-row" style={styles.searchRow}>
            <input
              ref={searchRef}
              className="multi-select-search"
              style={styles.search}
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder={`Search ${label.toLowerCase()}…`}
            />
          </div>
          <div className="multi-select-menu-header" style={styles.header}>
            All {label.toLowerCase()}
          </div>
          <div className="multi-select-list" style={styles.list}>
            {filteredOptions.length === 0 ? (
              <div className="multi-select-empty" style={styles.empty}>
                No results
              </div>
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
                    style={optionStyle(checked, hovered === option)}
                    onMouseEnter={() => setHovered(option)}
                    onMouseLeave={() => setHovered((h) => (h === option ? null : h))}
                    onClick={() => toggleOption(option)}
                  >
                    <span
                      className={`multi-select-check ${checked ? "checked" : ""}`}
                      style={checkStyle(checked)}
                      aria-hidden="true"
                    >
                      {checked ? "✓" : ""}
                    </span>
                    <span className="multi-select-option-label" style={styles.optionLabel}>
                      {option}
                    </span>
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
