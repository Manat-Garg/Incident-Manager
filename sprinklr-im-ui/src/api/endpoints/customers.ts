import { request } from "../client";
import { Customer, CustomerIncidentHistoryQuery } from "../../types/customer";
import { CustomerIncidentListResponse } from "../../types/incident";

export async function getCustomers(): Promise<Customer[]> {
  return request<Customer[]>("/api/customers", { method: "GET" });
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
