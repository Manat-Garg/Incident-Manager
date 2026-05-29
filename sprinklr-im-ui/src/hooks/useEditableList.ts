import { useState, useCallback, useMemo, useEffect } from "react";

export type EditableListState<T> = {
  items: T[];
  isEditing: boolean;
  isSaving: boolean;
  hasChanges: boolean;
  enterEditMode: () => void;
  addItem: (item: T) => void;
  updateItem: (index: number, item: T) => void;
  removeItem: (index: number) => void;
  save: (onSave: (items: T[]) => Promise<void>) => Promise<void>;
  cancel: () => void;
};

export function useEditableList<T>(
  originalItems: T[],
  options?: { isEqual?: (a: T, b: T) => boolean }
): EditableListState<T> {
  const [items, setItems] = useState<T[]>([]);
  const [snapshot, setSnapshot] = useState<T[]>([]);
  const [isEditing, setIsEditing] = useState(false);
  const [isSaving, setIsSaving] = useState(false);

  useEffect(() => {
    if (!isEditing) {
      setSnapshot(originalItems);
      setItems(originalItems);
    }
  }, [originalItems, isEditing]);

  const enterEditMode = useCallback(() => {
    setSnapshot(originalItems);
    setItems(originalItems);
    setIsEditing(true);
  }, [originalItems]);

  const addItem = useCallback((item: T) => {
    setItems((prev) => [...prev, item]);
  }, []);

  const updateItem = useCallback((index: number, item: T) => {
    setItems((prev) => {
      const next = [...prev];
      next[index] = item;
      return next;
    });
  }, []);

  const removeItem = useCallback((index: number) => {
    setItems((prev) => prev.filter((_, i) => i !== index));
  }, []);

  const hasChanges = useMemo(() => {
    if (items.length !== snapshot.length) return true;
    const eq = options?.isEqual ?? ((a, b) => JSON.stringify(a) === JSON.stringify(b));
    return items.some((item, i) => !eq(item, snapshot[i]));
  }, [items, snapshot, options?.isEqual]);

  const save = useCallback(
    async (onSave: (items: T[]) => Promise<void>) => {
      setIsSaving(true);
      try {
        await onSave(items);
        setSnapshot(items);
        setIsEditing(false);
      } finally {
        setIsSaving(false);
      }
    },
    [items]
  );

  const cancel = useCallback(() => {
    setItems(snapshot);
    setIsEditing(false);
  }, [snapshot]);

  return {
    items,
    isEditing,
    isSaving,
    hasChanges,
    enterEditMode,
    addItem,
    updateItem,
    removeItem,
    save,
    cancel,
  };
}
