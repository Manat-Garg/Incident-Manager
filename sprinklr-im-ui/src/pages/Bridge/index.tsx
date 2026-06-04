import PageLayout from "../../components/layout/PageLayout";

export default function BridgePage() {
  return (
    <PageLayout
      breadcrumbs={[
        { label: "Home", href: "/" },
        { label: "Bridge" },
      ]}
      header={{
        title: "Bridge",
        subtitle: "Bridge operations are not wired in this UI yet.",
      }}
    >
      <div className="card-grid">
        <section className="story-card">
          <h2>Coming Soon</h2>
          <p className="muted-text">
            This page is a safe placeholder so the app renders a visible screen
            until the bridge workflow is implemented.
          </p>
        </section>
      </div>
    </PageLayout>
  );
}
