import { useAuth } from "../../rbac/hooks";

function getInitials(email: string): string {
  const local = email.split("@")[0];
  const parts = local.split(/[._-]/);
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }
  return local.slice(0, 2).toUpperCase();
}

export default function UserProfileBadge() {
  const { user } = useAuth();

  const email = user?.email;
  const displayEmail = email || "Unknown User";
  const initials = email ? getInitials(email) : "UU";

  return (
    <div
      className="user-profile-badge"
      aria-label="Logged in user"
      tabIndex={0}
      role="img"
    >
      <span className="user-profile-badge-avatar">{initials}</span>
      <span className="user-profile-tooltip">{displayEmail}</span>
    </div>
  );
}
