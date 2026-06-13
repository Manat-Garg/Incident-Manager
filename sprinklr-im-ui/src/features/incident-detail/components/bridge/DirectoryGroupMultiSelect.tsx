import { useCallback, useEffect, useRef, useState } from "react";
import { searchDirectoryGroups, type DirectoryGroup } from "../../../../api/endpoints/directory";

type DirectoryGroupMultiSelectProps = {
  selectedIds: string[];
  onChange: (ids: string[]) => void;
  placeholder?: string;
};

export default function DirectoryGroupMultiSelect({
  selectedIds,
  onChange,
  placeholder = "Search Entra groups...",
}: DirectoryGroupMultiSelectProps) {
  const [groups, setGroups] = useState<DirectoryGroup[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState("");
  const [isOpen, setIsOpen] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (search.trim().length < 2) {
      setGroups([]);
      return;
    }

    const controller = new AbortController();
    const timer = window.setTimeout(() => {
      setLoading(true);
      searchDirectoryGroups(search.trim(), controller.signal)
        .then(setGroups)
        .catch((err) => {
          if (!(err instanceof DOMException && err.name === "AbortError")) {
            setGroups([]);
          }
        })
        .finally(() => setLoading(false));
    }, 250);

    return () => {
      controller.abort();
      window.clearTimeout(timer);
    };
  }, [search]);

  useEffect(() => {
    function handleClickOutside(e: MouseEvent) {
      if (
        containerRef.current &&
        !containerRef.current.contains(e.target as Node) &&
        menuRef.current &&
        !menuRef.current.contains(e.target as Node)
      ) {
        setIsOpen(false);
      }
    }
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  const toggleGroup = useCallback(
    (id: string) => {
      if (selectedIds.includes(id)) {
        onChange(selectedIds.filter((gid) => gid !== id));
      } else {
        onChange([...selectedIds, id]);
      }
    },
    [selectedIds, onChange],
  );

  return (
    <div className="group-multi-select" ref={containerRef}>
      <button
        type="button"
        className="group-multi-select-trigger"
        onClick={() => setIsOpen(!isOpen)}
      >
        {selectedIds.length === 0 ? (
          <span className="group-multi-select-placeholder">{placeholder}</span>
        ) : (
          <span className="group-multi-select-value">
            {selectedIds.length} Entra group{selectedIds.length !== 1 ? "s" : ""} selected
          </span>
        )}
        <span className="group-multi-select-caret">▾</span>
      </button>

      {isOpen && (
        <div className="group-multi-select-menu" ref={menuRef}>
          <input
            type="text"
            className="group-multi-select-search"
            placeholder="Search Entra groups..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            autoFocus
          />
          {loading ? (
            <div className="group-multi-select-loading">Searching groups...</div>
          ) : search.trim().length < 2 ? (
            <div className="group-multi-select-empty">Enter at least 2 characters</div>
          ) : groups.length === 0 ? (
            <div className="group-multi-select-empty">No groups found</div>
          ) : (
            groups.map((group) => {
              const isSelected = selectedIds.includes(group.id);
              return (
                <button
                  key={group.id}
                  type="button"
                  className={`group-multi-select-option${isSelected ? " selected" : ""}`}
                  onClick={() => toggleGroup(group.id)}
                >
                  <span className={`group-multi-select-checkbox${isSelected ? " checked" : ""}`}>
                    {isSelected ? "✓" : ""}
                  </span>
                  <span className="group-multi-select-option-name">{group.displayName}</span>
                  <span className="group-multi-select-option-count">Entra</span>
                </button>
              );
            })
          )}
        </div>
      )}
    </div>
  );
}
