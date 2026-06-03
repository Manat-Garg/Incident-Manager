import { useMemo, useCallback, useRef, useState } from "react";
import { useEditableList } from "../../../../hooks/useEditableList";
import EditableSectionShell from "../../../../components/shared/EditableSectionShell";
import { useCan } from "../../../../rbac/hooks";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";
import { ImportantUrlItem } from "../../../../types/incident";

export type LinkItem = {
  id: string;
  title: string;
  url: string;
};

type ImportantUrlsSectionProps = {
  urls: ImportantUrlItem[];
  onSave: (urls: LinkItem[]) => Promise<void>;
};

function deriveTitleFromUrl(url: string): string {
  try {
    const u = new URL(url);
    return u.hostname.replace(/^www\./, "");
  } catch {
    return url;
  }
}

function toLinkItems(urls: ImportantUrlItem[]): LinkItem[] {
  return urls.map((u, i) => ({
    id: u.id || `url-${i}-${u.url}`,
    title: u.title || deriveTitleFromUrl(u.url),
    url: u.url,
  }));
}

function isValidUrl(url: string): boolean {
  if (!url.trim()) return false;
  try {
    new URL(url);
    return true;
  } catch {
    return false;
  }
}

export default function ImportantUrlsSection({ urls, onSave }: ImportantUrlsSectionProps) {
  const canEdit = useCan(INCIDENT_UPDATE);
  const initialItems = useMemo(() => toLinkItems(urls), [urls]);
  const { items, isEditing, isSaving, hasChanges, enterEditMode, addItem, updateItem, removeItem, save, cancel } =
    useEditableList<LinkItem>(initialItems);

  const [editingIndex, setEditingIndex] = useState<number | null>(null);
  const [editDraft, setEditDraft] = useState<{ title: string; url: string }>({ title: "", url: "" });

  const handleSave = useCallback(async () => {
    await save(async (currentItems) => {
      await onSave(currentItems);
    });
  }, [save, onSave]);

  const newTitleRef = useRef<HTMLInputElement>(null);
  const newUrlRef = useRef<HTMLInputElement>(null);

  const handleAdd = useCallback(() => {
    const title = newTitleRef.current?.value.trim() ?? "";
    const url = newUrlRef.current?.value.trim() ?? "";
    if (!url) return;
    addItem({
      id: `link-new-${Date.now()}`,
      title: title || deriveTitleFromUrl(url),
      url,
    });
    if (newTitleRef.current) newTitleRef.current.value = "";
    if (newUrlRef.current) newUrlRef.current.value = "";
    newTitleRef.current?.focus();
  }, [addItem]);

  const handleStartEdit = useCallback((index: number) => {
    setEditingIndex(index);
    setEditDraft({ title: items[index].title, url: items[index].url });
  }, [items]);

  const handleCancelEdit = useCallback(() => {
    setEditingIndex(null);
    setEditDraft({ title: "", url: "" });
  }, []);

  const handleSaveEdit = useCallback(() => {
    if (editingIndex === null) return;
    if (!editDraft.url.trim()) return;
    updateItem(editingIndex, {
      ...items[editingIndex],
      title: editDraft.title || deriveTitleFromUrl(editDraft.url),
      url: editDraft.url.trim(),
    });
    handleCancelEdit();
  }, [editingIndex, editDraft, items, updateItem, handleCancelEdit]);

  const handleAddClick = useCallback(() => {
    enterEditMode();
    setTimeout(() => {
      newTitleRef.current?.focus();
    }, 50);
  }, [enterEditMode]);

  const invalidUrls = useMemo(() => {
    return items.filter((item) => !isValidUrl(item.url));
  }, [items]);

  const isEditingMode = isEditing;

  return (
    <EditableSectionShell
      title="Important URLs"
      count={items.length}
      isEditing={isEditingMode}
      isSaving={isSaving}
      hasChanges={hasChanges}
      onAdd={canEdit ? handleAddClick : undefined}
      onSave={handleSave}
      onCancel={cancel}
    >
      {items.length === 0 && !isEditingMode ? (
        <div className="muted-text section-empty-state-compact">
          No important URLs added.
        </div>
      ) : (
        <ul className="editable-list important-urls-list">
          {items.map((item, index) => {
            const isCurrentlyEditing = editingIndex === index;
            const displayTitle = item.title || deriveTitleFromUrl(item.url);
            return (
              <li key={item.id} className="editable-list-item important-url-item">
                {isCurrentlyEditing ? (
                  <div className="important-url-edit-form">
                    <input
                      className="search-input editable-list-input"
                      placeholder="Title"
                      value={editDraft.title}
                      onChange={(e) => setEditDraft((p) => ({ ...p, title: e.target.value }))}
                      disabled={isSaving}
                    />
                    <input
                      className={`search-input editable-list-input ${!isValidUrl(editDraft.url) && editDraft.url ? "editable-list-input-error" : ""}`}
                      placeholder="https://..."
                      value={editDraft.url}
                      onChange={(e) => setEditDraft((p) => ({ ...p, url: e.target.value }))}
                      disabled={isSaving}
                    />
                    <div className="important-url-edit-actions">
                      <button
                        className="topbar-button primary"
                        type="button"
                        onClick={handleSaveEdit}
                        disabled={isSaving || !editDraft.url.trim()}
                      >
                        Save
                      </button>
                      <button
                        className="topbar-button ghost"
                        type="button"
                        onClick={handleCancelEdit}
                        disabled={isSaving}
                      >
                        Cancel
                      </button>
                    </div>
                  </div>
                ) : isEditingMode ? (
                  <div className="important-url-view-mode">
                    <div className="important-url-content">
                      <span className="important-url-title">{displayTitle}</span>
                      <a
                        className="important-url-link"
                        href={item.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        title={item.url}
                      >
                        {item.url}
                      </a>
                    </div>
                    <div className="important-url-actions">
                      <button
                        className="topbar-button ghost"
                        type="button"
                        onClick={() => handleStartEdit(index)}
                        disabled={isSaving}
                        aria-label="Edit link"
                        title="Edit"
                      >
                        Edit
                      </button>
                      <button
                        className="topbar-button ghost"
                        type="button"
                        onClick={() => removeItem(index)}
                        disabled={isSaving}
                        aria-label="Remove link"
                        title="Remove"
                      >
                        ×
                      </button>
                    </div>
                  </div>
                ) : (
                  <div className="important-url-view-mode">
                    <div className="important-url-content">
                      <span className="important-url-title">{displayTitle}</span>
                      <a
                        className="important-url-link"
                        href={item.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        title={item.url}
                      >
                        {item.url}
                      </a>
                    </div>
                  </div>
                )}
              </li>
            );
          })}
        </ul>
      )}

      {isEditingMode && (
        <div className="editable-add-form">
          <div className="editable-list-row">
            <input
              ref={newTitleRef}
              className="search-input editable-list-input"
              placeholder="Title"
              disabled={isSaving}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  newUrlRef.current?.focus();
                }
              }}
            />
            <input
              ref={newUrlRef}
              className="search-input editable-list-input"
              placeholder="https://..."
              disabled={isSaving}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  handleAdd();
                }
              }}
            />
            <button className="topbar-button" type="button" onClick={handleAdd} disabled={isSaving}>
              + Add
            </button>
          </div>
          {invalidUrls.length > 0 && (
            <div className="editable-error">{invalidUrls.length} invalid URL(s). Please fix before saving.</div>
          )}
        </div>
      )}
    </EditableSectionShell>
  );
}
