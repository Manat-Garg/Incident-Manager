import Button from "../../../components/ui/Button";

type CreateCSOButtonProps = {
  onClick: () => void;
  className?: string;
};

export default function CreateCSOButton({ onClick, className = "" }: CreateCSOButtonProps) {
  return (
    <Button variant="primary" onClick={onClick} className={className}>
      + Create CSO
    </Button>
  );
}
