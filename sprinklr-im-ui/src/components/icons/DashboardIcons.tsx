export function SummaryIcon({ type }: { type: "total" | "active" | "pending" | "resolved" }) {
  switch (type) {
    case "active":
      return (
        <svg viewBox="0 0 24 24" className="summary-svg" aria-hidden="true">
          <path d="M13 2 L4 14 H11 L10 22 L20 9 H13 Z" fill="currentColor" />
        </svg>
      );
    case "pending":
      return (
        <svg viewBox="0 0 24 24" className="summary-svg" aria-hidden="true">
          <path d="M12 4 A8 8 0 1 0 12 20 A8 8 0 1 0 12 4 Z" fill="none" stroke="currentColor" strokeWidth="2" />
          <path d="M12 8 V12 L15 14" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
        </svg>
      );
    case "resolved":
      return (
        <svg viewBox="0 0 24 24" className="summary-svg" aria-hidden="true">
          <path d="M5 12 L10 17 L19 7" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      );
    default:
      return (
        <svg viewBox="0 0 24 24" className="summary-svg" aria-hidden="true">
          <path d="M4 12 C4 8 7 6 10 6 C11 3 14 2 17 4 C19 4 21 6 21 9 C22 10 22 13 20 14 C19 16 16 17 13 16 H9 C6 16 4 14 4 12 Z" fill="currentColor" />
        </svg>
      );
  }
}

export function SearchIcon() {
  return (
    <svg viewBox="0 0 24 24" className="search-svg" aria-hidden="true">
      <circle cx="11" cy="11" r="7" fill="none" stroke="currentColor" strokeWidth="2" />
      <path d="M16.5 16.5 L21 21" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
    </svg>
  );
}
