import { SearchIcon } from "../../../components/icons/DashboardIcons";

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
        <option value="SEV1">SEV1</option>
        <option value="SEV2">SEV2</option>
        <option value="SEV3">SEV3</option>
        <option value="SEV4">SEV4</option>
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
