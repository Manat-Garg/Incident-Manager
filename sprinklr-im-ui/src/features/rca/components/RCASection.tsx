type RCASectionProps = {
  title: string;
  isOpen: boolean;
  onToggle: () => void;
  dotVariant?: "default" | "warn" | "danger" | "success";
  children: React.ReactNode;
};

export default function RCASection({
  title,
  isOpen,
  onToggle,
  dotVariant = "default",
  children,
}: RCASectionProps) {
  const dotClass =
    dotVariant === "warn" ? "warn" : dotVariant === "danger" ? "danger" : dotVariant === "success" ? "success" : "";

  return (
    <div className={`rca-card ${isOpen ? "" : "collapsed"}`}>
      <button className="rca-card-header" type="button" onClick={onToggle}>
        <span className={`rca-dot ${dotClass}`} />
        {title}
        <span className={`rca-chevron ${isOpen ? "open" : ""}`} />
      </button>
      <div className="rca-section-content">{children}</div>
    </div>
  );
}
