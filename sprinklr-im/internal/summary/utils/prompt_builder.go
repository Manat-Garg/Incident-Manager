package utils

import (
	"encoding/json"
	"strings"

	"github.com/sprinklr/im-core/models"
)

func BuildPrompt(prev map[string]interface{}, events []models.ContextEvent) string {
	var builder strings.Builder

	builder.WriteString(`
You are an incident summarization system.

IMPORTANT RULES:
- ALWAYS maintain full context from previous summary
- Merge previous summary + new events
- NEVER delete valid past information
- ONLY update what has changed
- Output must be complete and self-contained
`)

	builder.WriteString("\n\nPREVIOUS SUMMARY:\n")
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
- Combine previous summary + new updates into ONE unified summary
- Do NOT hallucinate
- Do NOT output markdown
- Return ONLY valid JSON
- Always include all fields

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
