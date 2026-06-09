export interface Customer {
  id: string;
  dns: string;
  elb: string;
  lbName: string | null;
  env: string;
  partner: string;
  partnerId: string;
  type: string;
  spaceHostname: string | null;
  loginHostname: string | null;
  neoHostname: string | null;
  cdnName: string | null;
  cdnOrigin: string | null;
  netsuiteId: string | null;
  // derived display name — equals partner field
  name: string;
  customer_id: string;
}

export interface CustomerListResponse {
  customers: Customer[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface CustomerIncidentHistoryQuery {
  severity?: string;
  state?: string;
  from?: string;
  to?: string;
}
