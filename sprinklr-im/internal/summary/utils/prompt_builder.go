package utils

import (
	"encoding/json"
	"strings"

	"github.com/sprinklr/im-core/models"
)

func BuildPrompt(prev map[string]interface{}, events []models.ContextEvent) string {
	var builder strings.Builder
	builder.WriteString("PREVIOUS SUMMARY:\n")
	if prev != nil {
		b, _ := json.Marshal(prev)
		builder.WriteString(string(b))
	}
	builder.WriteString("\n\nNEW EVENTS:\n")
	for _, e := range events {
		builder.WriteString("- ")
		builder.WriteString(cleanText(e.Text))
		builder.WriteString("\n")
	}

	builder.WriteString(`
Instructions:
- Update summary incrementally
- Do NOT repeat unchanged info
- Do NOT hallucinate
- Return ONLY valid JSON with no markdown fences, no commentary, no extra text
- Use this exact schema:
{
  "current_state": "",
  "what_happened": "",
  "current_impact": "",
  "actions_taken": "",
  "open_questions": [],
  "next_steps": [],
  "confidence": "high|medium|low",
  "missing_sources": []
}
`)
	return builder.String()
}

func cleanText(text string) string {
	return strings.TrimSpace(text)
}
