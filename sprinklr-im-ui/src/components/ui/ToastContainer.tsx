import { Toast } from "../../hooks/useToast";

type ToastContainerProps = {
  toasts: Toast[];
  onDismiss: (id: string) => void;
};

export default function ToastContainer({ toasts, onDismiss }: ToastContainerProps) {
  if (toasts.length === 0) return null;

  return (
    <div className="toast-container" role="region" aria-live="polite" aria-label="Notifications">
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className={`toast-item toast-${toast.type}`}
          role="status"
        >
          <span className="toast-message">{toast.message}</span>
          <button
            className="toast-dismiss"
            type="button"
            onClick={() => onDismiss(toast.id)}
            aria-label="Dismiss notification"
          >
            ×
          </button>
        </div>
      ))}
    </div>
  );
}
