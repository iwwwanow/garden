import type { ReactNode } from "react";

export function PageContainer({
  children,
  className,
}: {
  children: ReactNode;
  className?: string;
}) {
  return (
    <main className={className ? `app-screen ${className}` : "app-screen"}>{children}</main>
  );
}

export function PageSection({
  children,
  className,
}: {
  children: ReactNode;
  className?: string;
}) {
  return (
    <section className={className ? `app-section ${className}` : "app-section"}>
      {children}
    </section>
  );
}

export function SectionHeader({
  title,
  action,
  titleId,
}: {
  title: string;
  action?: ReactNode;
  titleId?: string;
}) {
  return (
    <div className="app-section-head app-page-padding">
      <h2 className="app-section-title" id={titleId}>{title}</h2>
      {action}
    </div>
  );
}
