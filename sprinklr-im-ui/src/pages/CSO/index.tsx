import CSOFormExtended from "../../components/CSOFormExtended/CSOFormExtended";
import PageLayout from "../../components/layout/PageLayout";

export default function CSOPage() {
  return (
    <PageLayout
      breadcrumbs={[
        { label: "Home", href: "/" },
        { label: "Incidents", href: "/incidents" },
        { label: "New CSO" },
      ]}
      header={{
        title: "New CSO",
        subtitle: "Create a new Customer Service Outage incident",
      }}
    >
      <CSOFormExtended />
    </PageLayout>
  );
}
