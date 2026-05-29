import { useState, useCallback, useEffect } from "react";

export type UseEditableFieldResult<T> = {
  isEditing: boolean;
  isSaving: boolean;
  error: string | null;
  draftValue: T;
  enterEdit: () => void;
  handleSave: () => Promise<void>;
  handleCancel: () => void;
  setDraftValue: (value: T) => void;
};

export function useEditableField<T>(
  value: T,
  onSave: (value: T) => Promise<void>
): UseEditableFieldResult<T> {
  const [isEditing, setIsEditing] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [draftValue, setDraftValue] = useState<T>(value);

  useEffect(() => {
    if (!isEditing) {
      setDraftValue(value);
    }
  }, [value, isEditing]);

  const enterEdit = useCallback(() => {
    setDraftValue(value);
    setError(null);
    setIsEditing(true);
  }, [value]);

  const handleSave = useCallback(async () => {
    setIsSaving(true);
    setError(null);
    try {
      await onSave(draftValue);
      setIsEditing(false);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save");
    } finally {
      setIsSaving(false);
    }
  }, [draftValue, onSave]);

  const handleCancel = useCallback(() => {
    setDraftValue(value);
    setError(null);
    setIsEditing(false);
  }, [value]);

  return {
    isEditing,
    isSaving,
    error,
    draftValue,
    enterEdit,
    handleSave,
    handleCancel,
    setDraftValue,
  };
}
