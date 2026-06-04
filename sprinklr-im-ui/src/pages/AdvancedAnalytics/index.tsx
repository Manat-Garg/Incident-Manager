import PageLayout from "../../components/layout/PageLayout";

export default function AdvancedAnalytics() {
  return (
    <PageLayout
      breadcrumbs={[
        { label: "Home", href: "/" },
        { label: "Insights" },
      ]}
      header={{
        title: "Insights",
        subtitle: "Trends, metrics, and recurring incident analysis.",
      }}
    >
      <div className="card-grid">
        <section className="story-card">
          <h2>Coming Soon</h2>
          <p className="muted-text">
            Advanced analytics and trend analysis are under development.
          </p>
        </section>
      </div>
    </PageLayout>
  );
}
