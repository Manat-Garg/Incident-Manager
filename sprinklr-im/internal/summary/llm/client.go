package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

type OllamaResponse struct {
	Response string `json:"response"`
}

func GenerateSummary(prompt string) (map[string]interface{}, error) {
	baseURL := strings.TrimSpace(os.Getenv("OLLAMA_BASE_URL"))
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	model := strings.TrimSpace(os.Getenv("OLLAMA_MODEL"))
	if model == "" {
		model = "mistral"
	}

	body := map[string]interface{}{
		"model":  model,
		"prompt": prompt,
		"stream": false,
	}

	b, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", baseURL+"/api/generate", bytes.NewBuffer(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("failed to close response body", "error", err)
		}
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fallbackSummary(prompt, fmt.Errorf("ollama api error: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body))))
	}

	var llmResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&llmResp); err != nil {
		return nil, err
	}

	text := strings.TrimSpace(llmResp.Response)
	if text == "" {
		return fallbackSummary(prompt, fmt.Errorf("empty ollama response"))
	}

	var parsed map[string]interface{}

	clean := extractJSON(text)

	if err := json.Unmarshal([]byte(clean), &parsed); err != nil {
		return fallbackSummary(prompt, fmt.Errorf("failed to parse ollama JSON: %v", err))
	}

	return parsed, nil
}

func fallbackSummary(prompt string, err error) (map[string]interface{}, error) {
	_ = prompt
	_ = err
	return map[string]interface{}{
		"status":          "fallback",
		"current_state":   "Summary generation is temporarily unavailable",
		"what_happened":   "The local LLM service did not return a structured summary.",
		"current_impact":  "Impact details are pending until Ollama responds normally.",
		"actions_taken":   "",
		"open_questions":  []interface{}{},
		"next_steps":      []interface{}{"Start Ollama and pull a model.", "Retry summary generation after the local model is ready."},
		"confidence":      "low",
		"missing_sources": []interface{}{"ollama_response_unavailable"},
	}, nil
}

func extractJSON(text string) string {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")

	if start >= 0 && end > start {
		return text[start : end+1]
	}

	return text
}
