import type { ReactNode } from "react";
import Breadcrumbs, { type BreadcrumbItem } from "../../navigation/Breadcrumbs";
import PageHeader, { type PageHeaderProps } from "../PageHeader";

export type PageLayoutProps = {
  breadcrumbs?: BreadcrumbItem[];
  header?: PageHeaderProps;
  actions?: ReactNode;
  children: ReactNode;
  className?: string;
};

export default function PageLayout({ breadcrumbs, header, actions, children, className }: PageLayoutProps) {
  return (
    <div className={`page-content${className ? ` ${className}` : ""}`}>
      {breadcrumbs && <Breadcrumbs items={breadcrumbs} />}
      {header && <PageHeader {...header} />}
      {actions && <div className="page-actions">{actions}</div>}
      {children}
    </div>
  );
}
