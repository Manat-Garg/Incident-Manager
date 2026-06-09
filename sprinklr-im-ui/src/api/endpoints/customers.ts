import { request } from "../client";
import { CustomerIncidentHistoryQuery, CustomerListResponse } from "../../types/customer";
import { CustomerIncidentListResponse } from "../../types/incident";

export async function getCustomers(params?: {
  page?: number;
  page_size?: number;
  env?: string;
  q?: string;
}): Promise<CustomerListResponse> {
  const query: Record<string, string | undefined> = {
    page: params?.page?.toString(),
    page_size: params?.page_size?.toString(),
    env: params?.env,
    q: params?.q,
  };
  const raw = await request<CustomerListResponse>("/api/customers", { method: "GET" }, query);
  // Normalise field names for shared usage across the app
  return {
    ...raw,
    customers: raw.customers.map((c: CustomerListResponse["customers"][number]) => ({
      ...c,
      name: c.partner ?? c.name,
      customer_id: c.partnerId ?? c.customer_id,
    })),
  };
}

export async function getCustomerIncidentHistory(
  customerId: string,
  filters?: CustomerIncidentHistoryQuery
): Promise<CustomerIncidentListResponse["incidents"]> {
  const response = await request<CustomerIncidentListResponse>(
    `/api/customers/${customerId}/incidents`,
    { method: "GET" },
    filters as Record<string, string | undefined> | undefined
  );
  return response.incidents;
}
