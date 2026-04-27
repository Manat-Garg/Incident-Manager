import { useEffect, useMemo, useState } from "react";
import { getIncidents } from "../../../services /incidents";

type CustomerListProps = {
  onSelectCustomer: (name: string) => void;
};

type CustomerDirectoryItem = {
  id: string;
  name: string;
};

const fallbackCustomers: CustomerDirectoryItem[] = [
  { id: "microsoft", name: "Microsoft" },
  { id: "google", name: "Google" },
  { id: "meta", name: "Meta" },
  { id: "samsung", name: "Samsung" },
  { id: "amazon", name: "Amazon" },
  { id: "mcdonalds", name: "McDonald's" },
  { id: "loreal", name: "L'Oreal" },
  { id: "cisco", name: "Cisco" },
  { id: "pg", name: "P&G" },
  { id: "uber", name: "Uber" },
  { id: "siemens", name: "Siemens" },
  { id: "lenovo", name: "Lenovo" },
  { id: "visa", name: "VISA" },
  { id: "netflix", name: "Netflix" },
  { id: "sony", name: "Sony" },
];

function titleCase(input: string): string {
  return input
    .replace(/[-_]/g, " ")
    .replace(/\b\w/g, (ch) => ch.toUpperCase());
}

export default function CustomerList({ onSelectCustomer }: CustomerListProps) {
  const [customers, setCustomers] = useState<CustomerDirectoryItem[]>(fallbackCustomers);
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    async function fetchCustomersFromIncidents() {
      setLoading(true);
      try {
        const incidents = await getIncidents();
        const discovered = new Map<string, CustomerDirectoryItem>();

        incidents.forEach((incident) => {
          const incidentAny = incident as unknown as {
            customer_id?: string;
            customerId?: string;
            metadata?: { customer_id?: string; customer_name?: string };
          };
          const customerId =
            incidentAny.customer_id ||
            incidentAny.customerId ||
            incidentAny.metadata?.customer_id;
          if (!customerId) {
            return;
          }

          const displayName = incidentAny.metadata?.customer_name || titleCase(customerId);
          discovered.set(customerId, { id: customerId, name: displayName });
        });

        if (discovered.size > 0) {
          setCustomers(Array.from(discovered.values()));
        } else {
          setCustomers(fallbackCustomers);
        }
      } catch {
        setCustomers(fallbackCustomers);
      } finally {
        setLoading(false);
      }
    }

    fetchCustomersFromIncidents();
  }, []);

  const visibleCustomers = useMemo(() => {
    const normalized = search.trim().toLowerCase();
    if (!normalized) {
      return customers;
    }
    return customers.filter((customer) => customer.name.toLowerCase().includes(normalized));
  }, [customers, search]);

  return (
    <div className="page-content">
      <header className="page-header">
        <div>
          <h1>Customers Dashboard</h1>
          <p>{customers.length} customer accounts · Click a customer to view incident history</p>
        </div>
      </header>

      <input
        className="search-input"
        placeholder="Search customers..."
        value={search}
        onChange={(event) => setSearch(event.target.value)}
      />
      {loading ? <div className="muted-text">Refreshing customer directory from incidents...</div> : null}

      <div className="customer-grid">
        {visibleCustomers.map((customer) => (
          <button
            key={customer.id}
            className="customer-card"
            type="button"
            onClick={() => onSelectCustomer(customer.name)}
          >
            {customer.name}
          </button>
        ))}
      </div>
    </div>
  );
}