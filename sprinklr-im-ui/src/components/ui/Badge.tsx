type BadgeTone = "red" | "orange" | "green" | "blue" | "purple";

type BadgeProps = {
  tone: BadgeTone;
  children: React.ReactNode;
  className?: string;
};

export default function Badge({ tone, children, className = "" }: BadgeProps) {
  return <span className={`badge ${tone} ${className}`}>{children}</span>;
}
