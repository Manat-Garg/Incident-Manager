import { useState, useMemo } from "react";
import type { ActionItem } from "../../../../types/actionItem";
import type { IntegrationJobRecord } from "../../../../types/incident";
import ActionItemModal from "./ActionItemModal";

type ActionItemsTabProps = {
  actionItems: ActionItem[];
  integrationJobs?: IntegrationJobRecord[];
  loading: boolean;
  onCreate: (payload: { title: string; description: string; assignee: string; due_date: string }) => Promise<void>;
  onUpdate: (id: string, payload: { title?: string; description?: string; assignee?: string; status?: string; due_date: string }) => Promise<void>;
  onDelete: (id: string) => Promise<void>;
};

type JiraSyncState =
  | { status: "synced"; ticketId: string; ticketUrl: string }
  | { status: "pending" }
  | { status: "failed" };

function buildJiraSyncMap(
  actionItems: ActionItem[],
  jobs?: IntegrationJobRecord[],
): Map<string, JiraSyncState> {
  const map = new Map<string, JiraSyncState>();

  if (!jobs) return map;

  const actionJobs = jobs.filter((j) => j.type === "actionitem.create");

  for (const item of actionItems) {
    if (item.external_ticket_id && item.external_ticket_url) {
      map.set(item.id, {
        status: "synced",
        ticketId: item.external_ticket_id,
        ticketUrl: item.external_ticket_url,
      });
      continue;
    }

    const itemJobs = actionJobs.filter(
      (j) => j.metadata?.action_item_id === item.id,
    );

    const pendingJob = itemJobs.find(
      (j) => j.status === "pending" || j.status === "running",
    );
    const failedJob = itemJobs.find((j) => j.status === "failed");

    if (pendingJob) {
      map.set(item.id, { status: "pending" });
    } else if (failedJob) {
      map.set(item.id, { status: "failed" });
    }
  }

  return map;
}

const STATUS_TONES: Record<string, string> = {
  open: "blue",
  in_progress: "orange",
  done: "green",
  cancelled: "purple",
};

export default function ActionItemsTab({
  actionItems,
  integrationJobs,
  loading,
  onCreate,
  onUpdate,
  onDelete,
}: ActionItemsTabProps) {
  const [modalOpen, setModalOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<ActionItem | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);

  const jiraSyncMap = useMemo(
    () => buildJiraSyncMap(actionItems, integrationJobs),
    [actionItems, integrationJobs],
  );

  const handleCreate = async (payload: { title: string; description: string; assignee: string; due_date: string }) => {
    await onCreate(payload);
    setModalOpen(false);
  };

  const handleEdit = async (payload: { title: string; description: string; assignee: string; due_date: string; status: string }) => {
    if (!editingItem) return;
    await onUpdate(editingItem.id, payload);
    setEditingItem(null);
  };

  const handleDelete = async (id: string) => {
    setDeletingId(id);
    try {
      await onDelete(id);
    } finally {
      setDeletingId(null);
    }
  };

  const sortedItems = [...actionItems].sort((a, b) => {
    const statusOrder = { open: 0, in_progress: 1, done: 2, cancelled: 3 };
    const aOrder = statusOrder[a.status as keyof typeof statusOrder] ?? 4;
    const bOrder = statusOrder[b.status as keyof typeof statusOrder] ?? 4;
    if (aOrder !== bOrder) return aOrder - bOrder;
    return new Date(a.created_at).getTime() - new Date(b.created_at).getTime();
  });

  return (
    <div className="action-items-tab">
      <div className="action-items-header">
        <div>
          <h2 className="action-items-title">Action Items</h2>
          <p className="muted-text">Track post-incident action items and follow-ups</p>
        </div>
        <button
          className="topbar-button primary"
          type="button"
          onClick={() => setModalOpen(true)}
        >
          Create Action Item
        </button>
      </div>

      {loading && actionItems.length === 0 ? (
        <div className="loading-overlay">
          <div className="loading-spinner" />
          <div className="muted-text">Loading action items...</div>
        </div>
      ) : sortedItems.length === 0 ? (
        <div className="action-items-empty">
          <p className="muted-text">No action items yet.</p>
          <button
            className="topbar-button"
            type="button"
            onClick={() => setModalOpen(true)}
          >
            Create Action Item
          </button>
        </div>
      ) : (
        <div className="action-items-list">
          {sortedItems.map((item) => (
            <div key={item.id} className="action-item-row">
              <h3 className="action-item-title">{item.title}</h3>
              <span className={`badge ${STATUS_TONES[item.status] ?? "blue"} action-item-status`}>
                {item.status.replace("_", " ")}
              </span>

              {item.description && (
                <p className="action-item-description">{item.description}</p>
              )}

              <div className="action-item-meta">
                {item.assignee && (
                  <span className="action-item-meta-item">
                    <span className="action-item-meta-label">Assignee:</span>
                    <span className="action-item-meta-value">{item.assignee}</span>
                  </span>
                )}
                {item.due_date && (
                  <span className="action-item-meta-item">
                    <span className="action-item-meta-label">Due:</span>
                    <span className="action-item-meta-value">{formatDate(item.due_date)}</span>
                  </span>
                )}
                <JiraLinkage sync={jiraSyncMap.get(item.id)} />
              </div>

              <div className="action-item-actions">
                <button
                  className="action-item-action-btn"
                  type="button"
                  onClick={() => setEditingItem(item)}
                >
                  Edit
                </button>
                <button
                  className="action-item-action-btn danger"
                  type="button"
                  onClick={() => handleDelete(item.id)}
                  disabled={deletingId === item.id}
                >
                  {deletingId === item.id ? "Deleting..." : "Delete"}
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      {modalOpen && (
        <ActionItemModal
          mode="create"
          onSubmit={handleCreate}
          onCancel={() => setModalOpen(false)}
        />
      )}

      {editingItem && (
        <ActionItemModal
          mode="edit"
          item={editingItem}
          onSubmit={handleEdit}
          onCancel={() => setEditingItem(null)}
        />
      )}
    </div>
  );
}

function formatDate(dateStr: string): string {
  const d = new Date(dateStr);
  return d.toLocaleDateString([], { year: "numeric", month: "short", day: "numeric" });
}

function JiraLinkage({ sync }: { sync?: JiraSyncState }) {
  if (!sync) return null;

  if (sync.status === "synced") {
    return (
      <a
        href={sync.ticketUrl}
        target="_blank"
        rel="noopener noreferrer"
        className="action-item-jira-ref"
      >
        Jira: {sync.ticketId}
      </a>
    );
  }

  if (sync.status === "pending") {
    return (
      <span className="action-item-jira-pending">
        Syncing to Jira...
      </span>
    );
  }

  if (sync.status === "failed") {
    return (
      <span className="action-item-jira-failed">
        Jira sync failed
      </span>
    );
  }

  return null;
}
