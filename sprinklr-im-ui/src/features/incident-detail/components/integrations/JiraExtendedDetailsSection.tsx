import { useState, useCallback, useEffect, useRef } from "react";
import { Incident } from "../../../../types/incident";
import { OperationalMetadata } from "../../hooks/useIncidentDetail";
import { mapIncidentToJira } from "../../utils/integrations";
import MultiSelect from "../../../incident-form/components/MultiSelect";
import DetailLink from "../../../../components/shared/DetailLink";
import { useCan } from "../../../../rbac/hooks";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";
import { useFormOptions } from "../../../incident-form/hooks/useFormOptions";
import { getCustomers } from "../../../../api/endpoints/customers";
import PeoplePicker from "../../../../components/common/PeoplePicker";
import type { PeoplePickerUser } from "../../../../types/peoplePicker";

type JiraExtendedDetailsSectionProps = {
  incident: Incident | null;
  metadata: OperationalMetadata;
  onUpdateMetadata: (patch: Partial<OperationalMetadata>) => Promise<void>;
};

function ChipList({ values }: { values: string[] }) {
  if (values.length === 0) return <span className="muted-text">—</span>;
  return (
    <div className="jira-chip-list">
      {values.map((v) => (
        <span key={v} className="jira-chip">
          {v}
        </span>
      ))}
    </div>
  );
}

export default function JiraExtendedDetailsSection({
  incident,
  metadata,
  onUpdateMetadata,
}: JiraExtendedDetailsSectionProps) {
  const canEdit = useCan(INCIDENT_UPDATE);
  const jira = mapIncidentToJira(incident);
  const [isEditing, setIsEditing] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [draft, setDraft] = useState<Partial<OperationalMetadata>>({});
  // Customer options come from the customers directory (same source as the
  // Customers page) via server-side search — there are thousands, so we query
  // the API as the user types rather than loading them all.
  const [customerResults, setCustomerResults] = useState<string[]>([]);
  const customerSearchTimer = useRef<number | null>(null);
  const latestQuery = useRef<string>("");

  const fetchCustomers = useCallback((q: string) => {
    getCustomers({ page: 1, page_size: 50, q: q.trim() || undefined })
      .then((res) => {
        if (latestQuery.current !== q) return;
        const names = Array.from(
          new Set(res.customers.map((c) => c.name).filter((n): n is string => !!n))
        );
        setCustomerResults(names);
      })
      .catch(() => {
        if (latestQuery.current !== q) return;
        setCustomerResults([]);
      });
  }, []);

  // Initial customer list (unfiltered) so the dropdown isn't empty on open.
  useEffect(() => {
    latestQuery.current = "";
    fetchCustomers("");
  }, [fetchCustomers]);

  // Cleanup timer on unmount
  useEffect(() => {
    return () => {
      if (customerSearchTimer.current) {
        window.clearTimeout(customerSearchTimer.current);
      }
    };
  }, []);

  const handleCustomerSearch = useCallback((q: string) => {
    latestQuery.current = q;
    if (customerSearchTimer.current) window.clearTimeout(customerSearchTimer.current);
    customerSearchTimer.current = window.setTimeout(() => fetchCustomers(q), 250);
  }, [fetchCustomers]);

  const {
    solutionOptions,
    causeOptions,
    extendedCustomerOptions,
    environmentOptions,
    regionOptions,
    sourceOptions,
    componentOptions,
    impactOptions,
    classificationOptions,
  } = useFormOptions();

  const labelsFrom = (opts: { label: string }[]) => opts.map((o) => o.label);

  const fieldConfig: Array<{
    key: keyof OperationalMetadata;
    label: string;
    isArray: boolean;
    options?: string[];
  }> = [
    { key: "assignee", label: "Assignee", isArray: false },
    { key: "functionalSolutions", label: "Functional Solution", isArray: true, options: labelsFrom(solutionOptions) },
    { key: "causes", label: "Cause", isArray: true, options: labelsFrom(causeOptions) },
    { key: "customers", label: "Customer/s", isArray: true, options: customerResults.length ? customerResults : labelsFrom(extendedCustomerOptions) },
    { key: "impactedEnvironments", label: "Impacted Environment/s", isArray: true, options: labelsFrom(environmentOptions) },
    { key: "regions", label: "Region", isArray: true, options: labelsFrom(regionOptions) },
    { key: "sourceOfRequests", label: "Source of Request", isArray: true, options: labelsFrom(sourceOptions) },
    { key: "components", label: "Components", isArray: true, options: labelsFrom(componentOptions) },
    { key: "impacts", label: "Impact", isArray: true, options: labelsFrom(impactOptions) },
    { key: "classifications", label: "Classification", isArray: true, options: labelsFrom(classificationOptions) },
  ];

  const enterEdit = useCallback(() => {
    setDraft({ ...metadata });
    setError(null);
    setIsEditing(true);
  }, [metadata]);

  const handleCancel = useCallback(() => {
    setIsEditing(false);
    setError(null);
  }, []);

  const handleSave = useCallback(async () => {
    setIsSaving(true);
    setError(null);
    try {
      const patch: Partial<OperationalMetadata> = {};
      for (const { key } of fieldConfig) {
        const newVal = draft[key];
        const oldVal = metadata[key];
        if (newVal !== undefined && JSON.stringify(newVal) !== JSON.stringify(oldVal)) {
          (patch as Record<string, unknown>)[key] = newVal;
        }
      }
      // assigneeEmail isn't a fieldConfig entry, but it rides along with assignee
      // so the backend can resolve the Jira accountId. Include it when assignee changed.
      if ("assignee" in patch && draft.assigneeEmail !== undefined) {
        patch.assigneeEmail = draft.assigneeEmail;
      }
      if (Object.keys(patch).length > 0) {
        await onUpdateMetadata(patch);
      }
      setIsEditing(false);
    } catch {
      setError("Failed to save changes.");
    } finally {
      setIsSaving(false);
    }
  }, [draft, metadata, onUpdateMetadata, fieldConfig]);

  const updateDraft = (field: keyof OperationalMetadata, value: unknown) => {
    setDraft((prev) => ({ ...prev, [field]: value }));
  };

  const renderFieldValue = (field: (typeof fieldConfig)[number]) => {
    const value = metadata[field.key];
    if (field.isArray) {
      return <ChipList values={value as string[]} />;
    }
    return <span className="integration-field-value">{(value as string) || "—"}</span>;
  };

  const renderFieldEditor = (field: (typeof fieldConfig)[number]) => {
    const value = draft[field.key] ?? metadata[field.key];

    if (field.key === "assignee") {
      const assigneeEmail = (draft.assigneeEmail ?? metadata.assigneeEmail) as string;
      return (
        <PeoplePicker
          value={(value as string)
            ? { id: "", displayName: value as string, email: assigneeEmail || (value as string) }
            : null}
          onChange={(user: PeoplePickerUser | null) => {
            // Save the display name (shown in the UI) AND the email — the backend
            // resolves the email to a Jira accountId to set the ticket's Assignee.
            updateDraft("assignee", user?.displayName ?? "");
            updateDraft("assigneeEmail", user?.email ?? "");
          }}
          placeholder="Assignee"
        />
      );
    }

    const selected = (value as string[]) ?? [];

    if (field.key === "customers") {
      // Server-side search: results from the API plus any already-selected
      // customers (so their chips still render even when not in the results).
      const options = Array.from(new Set([...selected, ...(field.options ?? [])]));
      return (
        <MultiSelect
          label={field.label}
          options={options}
          values={selected}
          onChange={(vals) => updateDraft(field.key, vals)}
          onSearch={handleCustomerSearch}
          placeholder="Search customers…"
        />
      );
    }

    return (
      <MultiSelect
        label={field.label}
        options={field.options ?? []}
        values={selected}
        onChange={(vals) => updateDraft(field.key, vals)}
        placeholder={`Select ${field.label.toLowerCase()}`}
      />
    );
  };

  const syncStatusLabel =
    jira.syncStatus === "synced"
      ? "Synced"
      : jira.syncStatus === "pending"
        ? "Pending sync"
        : jira.syncStatus === "failed"
          ? "Sync failed"
          : "Not linked";

  const syncStatusClass =
    jira.syncStatus === "synced"
      ? "value-green"
      : jira.syncStatus === "pending"
        ? "value-orange"
        : jira.syncStatus === "failed"
          ? "value-red"
          : "";

  return (
    <div className="surface-card">
      <div className="table-header">
        <h3>Extended Details</h3>
        {isEditing ? (
          <div className="integration-actions-row">
            <button className="topbar-button" type="button" onClick={handleSave} disabled={isSaving}>
              {isSaving ? "Saving..." : "Save"}
            </button>
            <button className="topbar-button ghost" type="button" onClick={handleCancel} disabled={isSaving}>
              Cancel
            </button>
          </div>
        ) : canEdit ? (
          <button className="topbar-button" type="button" onClick={enterEdit}>
            Edit
          </button>
        ) : null}
      </div>

      <div className="integration-fields jira-link-section">
        <div className="integration-field">
          <span className="integration-field-label">Ticket</span>
          <DetailLink href={jira.ticketUrl} label="Jira" fallback={jira.ticketId || "Not linked"} />
        </div>
        <div className="integration-field">
          <span className="integration-field-label">Sync Status</span>
          <span className={`integration-field-value ${syncStatusClass}`}>{syncStatusLabel}</span>
        </div>
      </div>

      <div className="jira-extended-fields">
        {fieldConfig.map((field) => (
          <div key={field.key} className="jira-extended-field">
            <span className="integration-field-label">{field.label}</span>
            {isEditing ? renderFieldEditor(field) : renderFieldValue(field)}
          </div>
        ))}
      </div>

      {error ? <div className="editable-error">{error}</div> : null}
    </div>
  );
}
