type ButtonVariant = "default" | "primary" | "ghost";

type ButtonProps = {
  children: React.ReactNode;
  onClick?: () => void;
  variant?: ButtonVariant;
  type?: "button" | "submit";
  disabled?: boolean;
  className?: string;
};

export default function Button({
  children,
  onClick,
  variant = "default",
  type = "button",
  disabled = false,
  className = "",
}: ButtonProps) {
  const variantClass = variant === "primary" ? "primary" : variant === "ghost" ? "ghost" : "";
  return (
    <button
      className={`topbar-button ${variantClass} ${className}`}
      type={type}
      onClick={onClick}
      disabled={disabled}
    >
      {children}
    </button>
  );
}
