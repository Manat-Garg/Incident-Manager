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

func GenerateSummary(prompt string) (map[string]interface{}, error) {

	baseURL := strings.TrimSpace(os.Getenv("LLM_BASE_URL"))
	if baseURL == "" {
		baseURL = "http://localhost:4000/v1"
	}

	apiKey := strings.TrimSpace(os.Getenv("LLM_API_KEY"))

	model := strings.TrimSpace(os.Getenv("LLM_MODEL"))
	if model == "" {
		model = "gpt-4o"
	}

	body := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": "You are an incident summarization engine. ALWAYS return only valid JSON. Do not include explanation.",
			},
			{
				"role":    "user",
				"content": prompt,
			},
		},
		"temperature": 0.3,
		"response_format": map[string]string{
			"type": "json_object",
		},
	}

	b, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", baseURL+"/chat/completions", bytes.NewBuffer(b))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	//IMPORTANT
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return fallbackSummary(prompt, err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			// optional: log this
			slog.Error("failed to close response body", "error", err)
		}
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fallbackSummary(prompt,
			fmt.Errorf("liteLLM error: %s", string(body)))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fallbackSummary(prompt, err)
	}

	if len(result.Choices) == 0 {
		return fallbackSummary(prompt, fmt.Errorf("no choices returned"))
	}

	text := strings.TrimSpace(result.Choices[0].Message.Content)

	clean := extractJSON(text)

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(clean), &parsed); err != nil {
		return fallbackSummary(prompt, err)
	}

	return parsed, nil
}

func fallbackSummary(prompt string, err error) (map[string]interface{}, error) {
	// Surface the real reason the summary failed instead of silently returning
	// the canned template (previously this error was swallowed).
	slog.Error("summary LLM call failed — returning fallback",
		"error", err,
		"prompt_len", len(prompt),
	)

	return map[string]interface{}{
		"status":          "error",
		"current_state":   "Summary generation failed",
		"what_happened":   "The LLM service did not return a valid structured response.",
		"current_impact":  "Unable to compute impact without summary generation.",
		"actions_taken":   "",
		"open_questions":  []interface{}{},
		"next_steps":      []interface{}{"Check LLM API key", "Verify LiteLLM service is running", "Retry summary generation"},
		"confidence":      "low",
		"missing_sources": []interface{}{"llm_response_failed"},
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
