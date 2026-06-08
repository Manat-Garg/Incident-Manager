import { SearchIcon } from "../../../components/icons/DashboardIcons";
import { useFormOptions } from "../../incident-form/hooks/useFormOptions";

type DashboardFiltersProps = {
  searchQuery: string;
  onSearchChange: (value: string) => void;
  severityFilter: string;
  onSeverityChange: (value: string) => void;
  statusFilter: string;
  onStatusChange: (value: string) => void;
};

export default function DashboardFilters({
  searchQuery,
  onSearchChange,
  severityFilter,
  onSeverityChange,
  statusFilter,
  onStatusChange,
}: DashboardFiltersProps) {
  const { severityOptions } = useFormOptions();

  return (
    <div className="filter-row dashboard-filter-bar">
      <label className="search-field">
        <SearchIcon />
        <input
          className="search-input"
          placeholder="Search incidents..."
          value={searchQuery}
          onChange={(event) => onSearchChange(event.target.value)}
        />
      </label>
      <select
        className="filter-select"
        value={severityFilter}
        onChange={(event) => onSeverityChange(event.target.value)}
      >
        <option value="All">All Severity</option>
        {severityOptions.map((opt) => (
          <option key={opt.key} value={opt.key}>{opt.label}</option>
        ))}
      </select>
      <select
        className="filter-select"
        value={statusFilter}
        onChange={(event) => onStatusChange(event.target.value)}
      >
        <option value="All">All Status</option>
        <option value="Active">Active</option>
        <option value="Investigating">Investigating</option>
        <option value="Resolved">Resolved</option>
        <option value="Pending">Pending</option>
      </select>
    </div>
  );
}
