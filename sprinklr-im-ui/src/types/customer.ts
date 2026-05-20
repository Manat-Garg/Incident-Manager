export interface Customer {
  customer_id: string;
  name: string;
}

export interface CustomerIncidentHistoryQuery {
  severity?: string;
  state?: string;
  from?: string;
  to?: string;
}