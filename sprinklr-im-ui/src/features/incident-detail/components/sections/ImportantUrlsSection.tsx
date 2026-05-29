import { useMemo, useCallback, useRef } from "react";
import { useEditableList } from "../../../../hooks/useEditableList";
import EditableSectionShell from "../../../../components/shared/EditableSectionShell";
import { useCan } from "../../../../rbac/hooks";
import { INCIDENT_UPDATE } from "../../../../rbac/permissions";

export type LinkItem = {
  id: string;
  title: string;
  url: string;
};

type ImportantUrlsSectionProps = {
  urls: string[];
  onSave: (urls: string[]) => Promise<void>;
};

function deriveTitleFromUrl(url: string): string {
  try {
    const u = new URL(url);
    return u.hostname.replace(/^www\./, "");
  } catch {
    return url;
  }
}

function parseLinks(urls: string[]): LinkItem[] {
  return urls.map((url, index) => ({
    id: `link-${index}-${url}`,
    title: deriveTitleFromUrl(url),
    url,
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
  const initialItems = useMemo(() => parseLinks(urls), [urls]);
  const { items, isEditing, isSaving, hasChanges, enterEditMode, addItem, updateItem, removeItem, save, cancel } =
    useEditableList<LinkItem>(initialItems);

  const handleSave = useCallback(async () => {
    await save(async (currentItems) => {
      await onSave(currentItems.map((item) => item.url));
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

  const invalidUrls = useMemo(() => {
    return items.filter((item) => !isValidUrl(item.url));
  }, [items]);

  return (
    <EditableSectionShell
      title="Important URLs"
      count={items.length}
      isEditing={isEditing}
      isSaving={isSaving}
      hasChanges={hasChanges}
      onEdit={canEdit ? enterEditMode : undefined}
      onSave={handleSave}
      onCancel={cancel}
    >
      {items.length === 0 && !isEditing ? (
        <div className="muted-text section-empty-state-compact">
          No important URLs added.
        </div>
      ) : (
        <ul className="editable-list">
          {items.map((item, index) => (
            <li key={item.id} className="editable-list-item">
              {isEditing ? (
                <div className="editable-list-row">
                  <input
                    className="search-input editable-list-input"
                    placeholder="Title"
                    value={item.title}
                    onChange={(e) => updateItem(index, { ...item, title: e.target.value })}
                    disabled={isSaving}
                  />
                  <input
                    className={`search-input editable-list-input ${!isValidUrl(item.url) && item.url ? "editable-list-input-error" : ""}`}
                    placeholder="https://..."
                    value={item.url}
                    onChange={(e) => updateItem(index, { ...item, url: e.target.value })}
                    disabled={isSaving}
                  />
                  <button
                    className="topbar-button"
                    type="button"
                    onClick={() => removeItem(index)}
                    disabled={isSaving}
                    aria-label="Remove link"
                    title="Remove"
                  >
                    ×
                  </button>
                </div>
              ) : (
                <div className="attachment-item">
                  <span className="attachment-icon">🔗</span>
                  <a
                    className="attachment-name link-text"
                    href={item.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    title={item.url}
                  >
                    {item.title || item.url}
                  </a>
                </div>
              )}
            </li>
          ))}
        </ul>
      )}

      {isEditing && (
        <div className="editable-add-form">
          <div className="editable-list-row">
            <input
              ref={newTitleRef}
              className="search-input editable-list-input"
              placeholder="Title (optional)"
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
