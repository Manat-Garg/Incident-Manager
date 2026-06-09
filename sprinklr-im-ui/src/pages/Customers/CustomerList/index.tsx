import { useState, useEffect, useRef, useCallback } from "react";
import { useNavigate } from "react-router-dom";
import { getCustomers } from "../../../api/endpoints/customers";
import { Customer } from "../../../types/customer";
import Breadcrumbs from "../../../components/navigation/Breadcrumbs";
import "./Customers.css";

/* ── Env badge tone ───────────────────────────────── */
const PROD_RE = /^prod/i;
const QA_RE   = /^qa/i;

function envTone(env: string): string {
  if (PROD_RE.test(env)) return "blue";
  if (QA_RE.test(env))   return "purple";
  if (/staging|azrqa/i.test(env)) return "orange";
  return "green";
}

/* ── Initials avatar (no external requests) ──────── */
function initials(name: string) {
  const words = name.replace(/[^a-zA-Z0-9 ]/g, " ").trim().split(/\s+/);
  if (words.length === 1) return words[0].slice(0, 2).toUpperCase();
  return (words[0][0] + words[words.length - 1][0]).toUpperCase();
}

const AVATAR_COLORS = [
  { bg: "#E3F2FD", fg: "#1565C0" },
  { bg: "#E8F5E9", fg: "#2E7D32" },
  { bg: "#FFF3E0", fg: "#E65100" },
  { bg: "#F3E5F5", fg: "#6A1B9A" },
  { bg: "#E0F2F1", fg: "#00695C" },
  { bg: "#FFF8E1", fg: "#F57F17" },
];

function avatarColor(s: string) {
  let h = 0;
  for (let i = 0; i < s.length; i++) h = ((h << 5) - h + s.charCodeAt(i)) | 0;
  return AVATAR_COLORS[Math.abs(h) % AVATAR_COLORS.length];
}

function CustomerAvatar({ name }: { name: string }) {
  const color = avatarColor(name);
  return (
    <span className="cust-avatar" style={{ background: color.bg, color: color.fg }}>
      {initials(name)}
    </span>
  );
}

/* ── Sort icon ────────────────────────────────────── */
type SortDir = "asc" | "desc";

function SortIcon({ active, dir }: { active: boolean; dir: SortDir }) {
  return (
    <span className="cust-sort-icon" aria-hidden>
      <svg width="10" height="14" viewBox="0 0 10 14">
        <polyline points="1,5 5,1 9,5" fill="none" stroke="currentColor"
          strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round"
          opacity={active && dir === "asc" ? 1 : 0.3} />
        <polyline points="1,9 5,13 9,9" fill="none" stroke="currentColor"
          strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round"
          opacity={active && dir === "desc" ? 1 : 0.3} />
      </svg>
    </span>
  );
}

/* ── Types ────────────────────────────────────────── */
type SortKey = "partner" | "partnerId" | "env" | "dns";
const PER_PAGE = 50;

/* ── Debounce hook ────────────────────────────────── */
function useDebounced<T>(value: T, delay: number): T {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const id = setTimeout(() => setDebounced(value), delay);
    return () => clearTimeout(id);
  }, [value, delay]);
  return debounced;
}

/* ── Page ─────────────────────────────────────────── */
export default function CustomerList() {
  const navigate   = useNavigate();
  const [customers, setCustomers] = useState<Customer[]>([]);
  const [total, setTotal]         = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [loading, setLoading]     = useState(true);
  const [search, setSearch]       = useState("");
  const [envFilter, setEnvFilter] = useState("all");
  const [sortKey, setSortKey]     = useState<SortKey>("partner");
  const [sortDir, setSortDir]     = useState<SortDir>("asc");
  const [page, setPage]           = useState(1);
  const [envOptions, setEnvOptions] = useState<string[]>(["all"]);

  const debouncedSearch = useDebounced(search, 300);
  const abortRef = useRef<AbortController | null>(null);

  // Fetch one page from the server
  const fetchPage = useCallback(async (
    p: number,
    q: string,
    env: string,
  ) => {
    abortRef.current?.abort();
    abortRef.current = new AbortController();
    setLoading(true);
    try {
      const result = await getCustomers({
        page: p,
        page_size: PER_PAGE,
        q: q || undefined,
        env: env !== "all" ? env : undefined,
      });
      setCustomers(result.customers);
      setTotal(result.total);
      setTotalPages(result.total_pages);
    } finally {
      setLoading(false);
    }
  }, []);

  // Initial env options load (one-time, no filters)
  useEffect(() => {
    getCustomers({ page: 1, page_size: 1 }).then(() => {
      // env options populated from first data fetch below
    });
  }, []);

  // Fetch whenever filters/page change
  useEffect(() => {
    setPage(1);
  }, [debouncedSearch, envFilter]);

  useEffect(() => {
    fetchPage(page, debouncedSearch, envFilter);
  }, [page, debouncedSearch, envFilter, fetchPage]);

  // Build env options once on first load
  useEffect(() => {
    if (customers.length > 0 && envOptions.length === 1) {
      // populated via a separate full-env list call
    }
  }, [customers, envOptions]);

  // Load all env values once for the filter dropdown (lightweight: just envs)
  useEffect(() => {
    getCustomers({ page: 1, page_size: 200 }).then((r) => {
      const envs = Array.from(new Set(r.customers.map((c) => c.env))).sort();
      setEnvOptions(["all", ...envs]);
    });
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function toggleSort(key: SortKey) {
    if (sortKey === key) {
      setSortDir((d) => (d === "asc" ? "desc" : "asc"));
    } else {
      setSortKey(key);
      setSortDir("asc");
    }
    // client-side re-sort of current page only
    setCustomers((prev) => [...prev].sort((a, b) => {
      const av = (a[key] ?? "") as string;
      const bv = (b[key] ?? "") as string;
      return (sortKey === key && sortDir === "asc")
        ? bv.localeCompare(av)
        : av.localeCompare(bv);
    }));
  }

  const handleRowClick = useCallback(
    (c: Customer) => navigate(`/customer/${encodeURIComponent(c.partnerId)}`),
    [navigate]
  );

  const prodCount = customers.filter((c) => PROD_RE.test(c.env)).length;

  return (
    <div className="page-content cust-page">
      <Breadcrumbs items={[{ label: "Home", href: "/" }, { label: "Customers" }]} />

      {/* ── Page heading ── */}
      <header className="dashboard-header">
        <div>
          <h1>Customer Portfolio</h1>
          <p className="muted-text">
            {loading ? "Loading partners…" : `${total.toLocaleString()} partners`}
          </p>
        </div>
      </header>

      {/* ── Stats ── */}
      <div className="cust-stats">
        <div className="stat-card blue summary-card">
          <div className="summary-icon">
            <svg className="summary-svg" viewBox="0 0 20 20" fill="none">
              <circle cx="8" cy="7" r="4" stroke="currentColor" strokeWidth="1.6"/>
              <path d="M2 17c0-3.3 2.7-6 6-6h4c3.3 0 6 2.7 6 6" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round"/>
            </svg>
          </div>
          <div className="summary-value">{loading ? "—" : total.toLocaleString()}</div>
          <div className="summary-label">Total Partners</div>
        </div>
        <div className="stat-card purple summary-card">
          <div className="summary-icon">
            <svg className="summary-svg" viewBox="0 0 20 20" fill="none">
              <path d="M3 6l7-4 7 4v8l-7 4-7-4V6z" stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round"/>
            </svg>
          </div>
          <div className="summary-value">{loading ? "—" : (envOptions.length - 1)}</div>
          <div className="summary-label">Environments</div>
        </div>
        <div className="stat-card blue summary-card">
          <div className="summary-icon">
            <svg className="summary-svg" viewBox="0 0 20 20" fill="none">
              <rect x="3" y="3" width="14" height="14" rx="3" stroke="currentColor" strokeWidth="1.6"/>
              <path d="M7 10l2 2 4-4" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round"/>
            </svg>
          </div>
          <div className="summary-value">{loading ? "—" : prodCount.toLocaleString()}</div>
          <div className="summary-label">Production (this page)</div>
        </div>
        <div className="stat-card orange summary-card">
          <div className="summary-icon">
            <svg className="summary-svg" viewBox="0 0 20 20" fill="none">
              <circle cx="10" cy="10" r="7" stroke="currentColor" strokeWidth="1.6"/>
              <path d="M10 6v4l3 2" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round"/>
            </svg>
          </div>
          <div className="summary-value">{loading ? "—" : `${page} / ${totalPages}`}</div>
          <div className="summary-label">Page</div>
        </div>
      </div>

      {/* ── Controls ── */}
      <div className="cust-controls">
        <div className="search-field cust-search-field">
          <span className="search-icon">
            <svg width="14" height="14" viewBox="0 0 20 20" fill="none">
              <circle cx="9" cy="9" r="6" stroke="currentColor" strokeWidth="1.8"/>
              <path d="M14 14l3 3" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round"/>
            </svg>
          </span>
          <input
            className="search-input"
            placeholder="Filter by name, partner ID, or domain…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            aria-label="Search partners"
          />
          {search && (
            <button className="cust-clear" type="button" onClick={() => setSearch("")} aria-label="Clear search">×</button>
          )}
        </div>

        <select
          className="filter-select"
          value={envFilter}
          onChange={(e) => setEnvFilter(e.target.value)}
          aria-label="Filter by environment"
        >
          {envOptions.map((e) => (
            <option key={e} value={e}>{e === "all" ? "All Environments" : e}</option>
          ))}
        </select>

        {(search || envFilter !== "all") && (
          <button
            className="cust-clear-filters"
            type="button"
            onClick={() => { setSearch(""); setEnvFilter("all"); }}
          >
            Clear filters
          </button>
        )}

        <span className="cust-result-count muted-text">
          {loading ? "" : `${total.toLocaleString()} result${total !== 1 ? "s" : ""}`}
        </span>
      </div>

      {/* ── Table ── */}
      <div className="table-card cust-table-wrap">
        <div className="table-header">
          <h3>Partners</h3>
          {!loading && (
            <span className="muted-text" style={{ fontSize: "0.8rem" }}>
              Page {page} of {totalPages} · {PER_PAGE} per page
            </span>
          )}
        </div>

        <div className="cust-table-scroll">
          <table className="table cust-table">
            <thead>
              <tr>
                <th className="cust-th cust-th-sort" onClick={() => toggleSort("partner")}>
                  Partner Name <SortIcon active={sortKey === "partner"} dir={sortDir} />
                </th>
                <th className="cust-th cust-th-sort" onClick={() => toggleSort("partnerId")}>
                  Partner ID <SortIcon active={sortKey === "partnerId"} dir={sortDir} />
                </th>
                <th className="cust-th cust-th-sort" onClick={() => toggleSort("env")}>
                  Environment <SortIcon active={sortKey === "env"} dir={sortDir} />
                </th>
                <th className="cust-th cust-th-sort" onClick={() => toggleSort("dns")}>
                  DNS <SortIcon active={sortKey === "dns"} dir={sortDir} />
                </th>
                <th className="cust-th">Type</th>
              </tr>
            </thead>
            <tbody>
              {loading
                ? Array.from({ length: 10 }).map((_, i) => (
                    <tr key={i} className="cust-skeleton-row">
                      <td><span className="cust-skeleton-cell cust-skeleton-wide" /></td>
                      <td><span className="cust-skeleton-cell cust-skeleton-narrow" /></td>
                      <td><span className="cust-skeleton-cell cust-skeleton-narrow" /></td>
                      <td><span className="cust-skeleton-cell cust-skeleton-medium" /></td>
                      <td><span className="cust-skeleton-cell cust-skeleton-narrow" /></td>
                    </tr>
                  ))
                : customers.length === 0
                ? (
                  <tr>
                    <td colSpan={5} className="cust-empty-cell">
                      No partners match your filters.
                    </td>
                  </tr>
                )
                : customers.map((c) => (
                  <tr
                    key={c.id}
                    className="cust-row"
                    onClick={() => handleRowClick(c)}
                    tabIndex={0}
                    onKeyDown={(e) => e.key === "Enter" && handleRowClick(c)}
                    aria-label={`Open ${c.partner}`}
                  >
                    <td>
                      <div className="cust-name-cell">
                        <CustomerAvatar name={c.partner} />
                        <span className="cust-partner-name">{c.partner}</span>
                      </div>
                    </td>
                    <td><span className="cust-mono">#{c.partnerId}</span></td>
                    <td><span className={`badge ${envTone(c.env)}`}>{c.env}</span></td>
                    <td><span className="cust-dns">{c.dns || "—"}</span></td>
                    <td><span className="badge blue">{c.type}</span></td>
                  </tr>
                ))}
            </tbody>
          </table>
        </div>

        {/* ── Pagination ── */}
        {!loading && totalPages > 1 && (
          <div className="cust-pagination">
            <div className="cust-pagination-pill">
              <button className="cust-page-btn" disabled={page === 1} onClick={() => setPage(1)} aria-label="First page">«</button>
              <button className="cust-page-btn" disabled={page === 1} onClick={() => setPage((p) => p - 1)} aria-label="Previous page">‹</button>

              {Array.from({ length: Math.min(7, totalPages) }, (_, i) => {
                let p: number;
                if (totalPages <= 7)        p = i + 1;
                else if (page <= 4)         p = i + 1;
                else if (page >= totalPages - 3) p = totalPages - 6 + i;
                else                        p = page - 3 + i;
                return (
                  <button
                    key={p}
                    className={`cust-page-btn cust-page-num${page === p ? " active" : ""}`}
                    onClick={() => setPage(p)}
                    aria-current={page === p ? "page" : undefined}
                  >{p}</button>
                );
              })}

              <button className="cust-page-btn" disabled={page === totalPages} onClick={() => setPage((p) => p + 1)} aria-label="Next page">›</button>
              <button className="cust-page-btn" disabled={page === totalPages} onClick={() => setPage(totalPages)} aria-label="Last page">»</button>
            </div>
          </div>
        )}
      </div>
    </PageLayout>
  );
}
