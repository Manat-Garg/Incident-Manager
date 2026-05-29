type DetailLinkProps = {
  href?: string;
  label: string;
  fallback?: string;
};

export default function DetailLink({ href, label, fallback = "Not set" }: DetailLinkProps) {
  if (!href) {
    return <div className="link-text">{fallback}</div>;
  }

  return (
    <a
      className="link-text"
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      title={label}
    >
      {href}
    </a>
  );
}
