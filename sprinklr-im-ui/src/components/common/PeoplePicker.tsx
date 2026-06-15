import { useCallback, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import type { PeoplePickerUser } from "../../types/peoplePicker";
import { searchUsers } from "../../services/people";

type PeoplePickerState = "idle" | "loading" | "results" | "no-results" | "error";

type PeoplePickerProps = {
  value?: PeoplePickerUser | null;
  onChange: (user: PeoplePickerUser | null) => void;
  onInputValueChange?: (value: string) => void;
  inputId?: string;
  placeholder?: string;
  minChars?: number;
  debounceMs?: number;
  className?: string;
};

export default function PeoplePicker({
  value,
  onChange,
  onInputValueChange,
  inputId,
  placeholder = "Search for a person...",
  minChars = 2,
  debounceMs = 300,
  className = "",
}: PeoplePickerProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const menuRef = useRef<HTMLDivElement | null>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const abortRef = useRef<AbortController | null>(null);
  const debounceTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const latestRequestRef = useRef(0);

  const [query, setQuery] = useState("");
  const [results, setResults] = useState<PeoplePickerUser[]>([]);
  const [state, setState] = useState<PeoplePickerState>("idle");
  const [focusedIndex, setFocusedIndex] = useState(-1);
  const [isOpen, setIsOpen] = useState(false);
  const [menuStyle, setMenuStyle] = useState<React.CSSProperties>({});

  const clearAbort = useCallback(() => {
    if (abortRef.current) {
      abortRef.current.abort();
      abortRef.current = null;
    }
  }, []);

  const updateMenuPosition = useCallback(() => {
    if (!containerRef.current) return;
    const rect = containerRef.current.getBoundingClientRect();
    setMenuStyle({
      position: "fixed" as const,
      // Use viewport coordinates from getBoundingClientRect for fixed positioning.
      // Do NOT add window.scrollX / window.scrollY — fixed is relative to viewport.
      top: rect.bottom + 6,
      left: rect.left,
      width: rect.width,
      // Ensure the menu appears above all other UI layers (modals, sidebars, etc.).
      zIndex: 2147483647,
    });
  }, []);

  const performSearch = useCallback(
    async (searchQuery: string) => {
      const requestId = ++latestRequestRef.current;

      setState("loading");

      clearAbort();
      const controller = new AbortController();
      abortRef.current = controller;

      try {
        const users = await searchUsers(searchQuery, controller.signal);

        if (requestId !== latestRequestRef.current) {
          return;
        }

        setResults(users);
        setState(users.length === 0 ? "no-results" : "results");
        setFocusedIndex(-1);
      } catch (err) {
        if (err instanceof DOMException && err.name === "AbortError") {
          return;
        }
        if (requestId !== latestRequestRef.current) {
          return;
        }
        setState("error");
        setResults([]);
      }
    },
    [clearAbort],
  );

  const handleInputChange = useCallback(
    (next: string) => {
      setQuery(next);
      onInputValueChange?.(next);
      setFocusedIndex(-1);

      if (debounceTimerRef.current) {
        clearTimeout(debounceTimerRef.current);
      }

      clearAbort();

      const trimmed = next.trim();
      if (trimmed.length < minChars) {
        setState("idle");
        setResults([]);
        setIsOpen(false);
        return;
      }

      setIsOpen(true);

      debounceTimerRef.current = setTimeout(() => {
        void performSearch(trimmed);
      }, debounceMs);
    },
    [minChars, debounceMs, clearAbort, performSearch, onInputValueChange],
  );

  const selectUser = useCallback(
    (user: PeoplePickerUser) => {
      setQuery("");
      onInputValueChange?.("");
      setResults([]);
      setState("idle");
      setIsOpen(false);
      setFocusedIndex(-1);
      clearAbort();
      onChange(user);
    },
    [clearAbort, onChange, onInputValueChange],
  );

  const clearSelection = useCallback(
    (e: React.MouseEvent) => {
      e.stopPropagation();
      setQuery("");
      onInputValueChange?.("");
      setResults([]);
      setState("idle");
      setIsOpen(false);
      setFocusedIndex(-1);
      clearAbort();
      onChange(null);
      inputRef.current?.focus();
    },
    [clearAbort, onChange, onInputValueChange],
  );

  const closeDropdown = useCallback(() => {
    setIsOpen(false);
    setFocusedIndex(-1);
    clearAbort();
  }, [clearAbort]);

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent) => {
      if (!isOpen) {
        if (e.key === "ArrowDown" || e.key === "Enter") {
          if (state === "results" || state === "no-results" || state === "loading") {
            setIsOpen(true);
            updateMenuPosition();
          }
        }
        return;
      }

      switch (e.key) {
        case "ArrowDown": {
          e.preventDefault();
          setFocusedIndex((prev) =>
            prev < results.length - 1 ? prev + 1 : prev,
          );
          break;
        }
        case "ArrowUp": {
          e.preventDefault();
          setFocusedIndex((prev) => (prev > 0 ? prev - 1 : -1));
          break;
        }
        case "Enter": {
          e.preventDefault();
          if (focusedIndex >= 0 && focusedIndex < results.length) {
            selectUser(results[focusedIndex]);
          }
          break;
        }
        case "Escape": {
          e.preventDefault();
          closeDropdown();
          break;
        }
      }
    },
    [isOpen, state, results, focusedIndex, selectUser, closeDropdown, updateMenuPosition],
  );

  useEffect(() => {
    function handleOutsideClick(event: MouseEvent) {
      const target = event.target as Node | null;
      // If click is inside the control/container, do nothing
      if (containerRef.current && containerRef.current.contains(target)) {
        return;
      }

      // If click is inside the portaled menu, do nothing
      if (menuRef.current && menuRef.current.contains(target)) {
        return;
      }

      // Otherwise close the dropdown
      closeDropdown();
    }

    document.addEventListener("mousedown", handleOutsideClick);
    return () => document.removeEventListener("mousedown", handleOutsideClick);
  }, [closeDropdown]);

  useEffect(() => {
    if (!isOpen) return;

    updateMenuPosition();

    function handleScroll() {
      updateMenuPosition();
    }

    function handleResize() {
      updateMenuPosition();
    }

    window.addEventListener("scroll", handleScroll, true);
    window.addEventListener("resize", handleResize);
    return () => {
      window.removeEventListener("scroll", handleScroll, true);
      window.removeEventListener("resize", handleResize);
    };
  }, [isOpen, updateMenuPosition]);

  useEffect(() => {
    return () => {
      clearAbort();
      if (debounceTimerRef.current) {
        clearTimeout(debounceTimerRef.current);
      }
    };
  }, [clearAbort]);

  const displayValue = value
    ? value.email && value.email !== value.displayName
      ? `${value.displayName} (${value.email})`
      : value.displayName
    : "";

  const menu = isOpen && (
    <div
      ref={menuRef}
      className="people-picker-menu"
      role="listbox"
      style={menuStyle}
    >
      {state === "loading" && (
        <div className="people-picker-loading">Searching...</div>
      )}

      {state === "no-results" && (
        <div className="people-picker-empty">No users found</div>
      )}

      {state === "error" && (
        <div className="people-picker-error">Search failed. Please try again.</div>
      )}

      {state === "results" &&
        results.map((user, index) => (
          <button
            key={user.id}
            type="button"
            className={`people-picker-option ${index === focusedIndex ? "focused" : ""} ${value?.id === user.id ? "selected" : ""}`}
            onClick={() => selectUser(user)}
            onMouseEnter={() => setFocusedIndex(index)}
            role="option"
            aria-selected={value?.id === user.id}
          >
            <span className="people-picker-option-primary">{user.displayName}</span>
            <span className="people-picker-option-secondary">{user.email}</span>
          </button>
        ))}
    </div>
  );

  return (
    <div className={`people-picker ${className}`} ref={containerRef}>
      <div
        className={`people-picker-control ${isOpen ? "open" : ""}`}
        onClick={() => inputRef.current?.focus()}
        role="combobox"
        aria-expanded={isOpen}
        aria-haspopup="listbox"
      >
        <input
          id={inputId}
          ref={inputRef}
          className="people-picker-input"
          type="text"
          value={value ? displayValue : query}
          placeholder={value ? "" : placeholder}
          onChange={(e) => handleInputChange(e.target.value)}
          onFocus={() => {
            if (state === "results" || state === "no-results" || state === "loading") {
              setIsOpen(true);
              updateMenuPosition();
            }
          }}
          onKeyDown={handleKeyDown}
          readOnly={value !== null && value !== undefined}
        />
        {(value || query) && (
          <button
            type="button"
            className="people-picker-clear"
            onClick={value ? clearSelection : () => handleInputChange("")}
            aria-label="Clear selection"
          >
            &times;
          </button>
        )}
        <span className="people-picker-caret" />
      </div>

      {typeof document !== "undefined" && isOpen && createPortal(menu, document.body)}
    </div>
  );
}
