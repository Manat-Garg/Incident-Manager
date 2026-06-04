import type { ReactNode } from "react";

export type PageHeaderProps = {
  title: string;
  subtitle?: string;
  actions?: ReactNode;
  metadata?: ReactNode;
};

export default function PageHeader({ title, subtitle, actions, metadata }: PageHeaderProps) {
  return (
    <header className="page-header">
      <div className="page-header-content">
        <h1>{title}</h1>
        {subtitle && <p className="page-header-subtitle">{subtitle}</p>}
        {metadata && <div className="page-header-metadata">{metadata}</div>}
      </div>
      {actions && <div className="page-header-actions">{actions}</div>}
    </header>
  );
}
