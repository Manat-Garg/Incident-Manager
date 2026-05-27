package workers

import "testing"

func TestNotificationState(t *testing.T) {
	metadata := map[string]any{
		"oncall_notify": map[string]any{
			"status":   "sent",
			"attempts": float64(2),
		},
	}

	status, attempts := notificationState(metadata)
	if status != "sent" {
		t.Fatalf("expected status sent, got %q", status)
	}
	if attempts != 2 {
		t.Fatalf("expected attempts 2, got %d", attempts)
	}
}

func TestResolveState(t *testing.T) {
	metadata := map[string]any{
		"oncall_notify": map[string]any{
			"resolve_status":   "sent",
			"resolve_attempts": float64(1),
		},
	}

	status, attempts := resolveState(metadata)
	if status != "sent" {
		t.Fatalf("expected status sent, got %q", status)
	}
	if attempts != 1 {
		t.Fatalf("expected attempts 1, got %d", attempts)
	}
}

func TestReadIntEnv(t *testing.T) {
	t.Setenv("TEST_INT_ENV", "42")
	if got := readIntEnv("TEST_INT_ENV", 7); got != 42 {
		t.Fatalf("expected 42, got %d", got)
	}

	t.Setenv("TEST_INT_ENV", "")
	if got := readIntEnv("TEST_INT_ENV", 7); got != 7 {
		t.Fatalf("expected fallback 7, got %d", got)
	}

	t.Setenv("TEST_INT_ENV", "not-a-number")
	if got := readIntEnv("TEST_INT_ENV", 7); got != 7 {
		t.Fatalf("expected fallback 7 for invalid value, got %d", got)
	}
}
