import { useState } from "react";
import PeoplePicker from "../../../../components/common/PeoplePicker";
import type { PeoplePickerUser } from "../../../../types/peoplePicker";
import { X } from "lucide-react";

type PeoplePickerWrapperProps = {
  selected: PeoplePickerUser[];
  onChange: (users: PeoplePickerUser[]) => void;
};

export default function PeoplePickerWrapper({
  selected,
  onChange,
}: PeoplePickerWrapperProps) {
  const [current, setCurrent] = useState<PeoplePickerUser | null>(null);

  const handleAdd = () => {
    if (!current) return;
    if (selected.some((u) => u.email.toLowerCase() === current.email.toLowerCase())) {
      setCurrent(null);
      return;
    }
    onChange([...selected, current]);
    setCurrent(null);
  };

  const handleRemove = (email: string) => {
    onChange(selected.filter((u) => u.email !== email));
  };

  const isDuplicate =
    current !== null &&
    selected.some((u) => u.email.toLowerCase() === current.email.toLowerCase());

  return (
    <div className="people-picker-wrapper">
      <div className="people-picker-wrapper-row">
        <PeoplePicker
          value={current}
          onChange={setCurrent}
          placeholder="Search for a person..."
        />
        <button
          type="button"
          className="topbar-button"
          onClick={handleAdd}
          disabled={!current || isDuplicate}
        >
          Add
        </button>
      </div>
      {isDuplicate && current && (
        <div className="people-picker-wrapper-duplicate">
          {current.displayName} is already in the list.
        </div>
      )}
      {selected.length > 0 && (
        <div className="people-picker-wrapper-list">
          {selected.map((user) => (
            <div key={user.id} className="people-picker-wrapper-item">
              <span className="people-picker-wrapper-item-name">{user.displayName}</span>
              <span className="people-picker-wrapper-item-email">{user.email}</span>
              <button
                type="button"
                className="people-picker-wrapper-item-remove"
                onClick={() => handleRemove(user.email)}
                aria-label={`Remove ${user.displayName}`}
              >
                <X size={14} />
              </button>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
