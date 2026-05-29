import CSOFormExtended from "../../components/CSOFormExtended/CSOFormExtended";

export default function CSOPage() {
  return (
    <div className="page-content">
      <header className="page-header">
        <div>
          <h1>New CSO</h1>
          <p>Create a new Customer Service Outage incident</p>
        </div>
      </header>
      <CSOFormExtended />
    </div>
  );
}
