package llm

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestGenerateSummary_ReturnsFallbackOnRateLimit(t *testing.T) {
	oldBaseURL := os.Getenv("OLLAMA_BASE_URL")
	oldModel := os.Getenv("OLLAMA_MODEL")
	oldClient := httpClient
	defer func() {
		_ = os.Setenv("OLLAMA_BASE_URL", oldBaseURL)
		_ = os.Setenv("OLLAMA_MODEL", oldModel)
		httpClient = oldClient
	}()
	_ = os.Setenv("OLLAMA_BASE_URL", "http://localhost:11434")
	_ = os.Setenv("OLLAMA_MODEL", "mistral")

	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusServiceUnavailable,
			Status:     "503 Service Unavailable",
			Body:       io.NopCloser(strings.NewReader(`{"error":"ollama unavailable"}`)),
			Header:     make(http.Header),
		}, nil
	})}

	parsed, err := GenerateSummary("incident test")
	if err != nil {
		t.Fatalf("expected fallback summary to be returned, got error: %v", err)
	}
	if parsed["status"] != "fallback" {
		t.Fatalf("expected fallback status, got %v", parsed["status"])
	}

	for _, key := range []string{"current_state", "what_happened", "current_impact", "actions_taken", "open_questions", "next_steps", "confidence", "missing_sources"} {
		if _, ok := parsed[key]; !ok {
			t.Fatalf("expected clean fallback summary to contain key %q, got %v", key, parsed)
		}
	}

	if _, ok := parsed["details"]; ok {
		t.Fatalf("expected fallback summary to avoid verbose details payload, got %v", parsed["details"])
	}
}
