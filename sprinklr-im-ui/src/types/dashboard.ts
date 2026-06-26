export interface DashboardOverview {
  active_incidents: number;
  critical_incidents: number;
  created_today: number;
  resolved_today: number;
}

export interface DashboardWorkflowMetric {
  key: string;
  label: string;
  value: number | null;
  unit: string;
  samples: number;
}

export interface DashboardActiveIncident {
  id: string;
  display_id: string;
  title: string;
  severity: string;
  team: string;
  service: string;
  current_state: string;
  created_at: string;
  updated_at: string;
}

export interface DashboardMonthlyTrendPoint {
  month: string;
  count: number;
}

export interface DashboardTrends {
  incident_volume: DashboardMonthlyTrendPoint[];
  incident_volume_by_severity: Record<string, DashboardMonthlyTrendPoint[]>;
  customers_impacted: DashboardMonthlyTrendPoint[];
}

export interface DashboardResponse {
  overview: DashboardOverview;
  workflow_metrics: DashboardWorkflowMetric[];
  active_incidents: DashboardActiveIncident[];
  trends: DashboardTrends;
}
