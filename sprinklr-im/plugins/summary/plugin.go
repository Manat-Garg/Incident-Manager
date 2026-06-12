package summary

import (
	"context"
	"fmt"

	"github.com/sprinklr/im-core/models"
	"github.com/sprinklr/im-core/plugins"
	"github.com/sprinklr/sprinklr-im/internal/summary/llm"
	"github.com/sprinklr/sprinklr-im/internal/summary/utils"
)

type Plugin struct{}

func NewPlugin() *Plugin {
	return &Plugin{}
}

func (p *Plugin) Name() string {
	return "default-summary"
}

func (p *Plugin) Generate(
	ctx context.Context,
	input *plugins.SummaryInput,
) (*plugins.SummaryOutput, error) {
	_ = ctx

	prev := map[string]interface{}{}
	if input.Previous != nil {
		prev = map[string]interface{}{
			"current_state":   input.Previous.CurrentState,
			"what_happened":   input.Previous.WhatHappened,
			"current_impact":  input.Previous.CurrentImpact,
			"actions_taken":   input.Previous.ActionsTaken,
			"open_questions":  input.Previous.OpenQuestions,
			"next_steps":      input.Previous.NextSteps,
			"confidence":      input.Previous.Confidence,
			"missing_sources": input.Previous.MissingSources,
		}
	}

	events := make([]models.ContextEvent, 0, len(input.Events))
	for _, e := range input.Events {
		events = append(events, models.ContextEvent{
			Text:       e.Text,
			Source:     e.Source,
			EventType:  e.EventType,
			OccurredAt: e.OccurredAt,
		})
	}

	prompt := utils.BuildPrompt(prev, events)
	parsed, err := llm.GenerateSummary(prompt)
	if err != nil {
		return nil, err
	}

	return toSummaryOutput(parsed), nil
}

func toSummaryOutput(parsed map[string]interface{}) *plugins.SummaryOutput {
	out := &plugins.SummaryOutput{Status: "success", Confidence: "low"}

	if status, ok := parsed["status"].(string); ok && status != "" {
		out.Status = status
	}
	if currentState, ok := parsed["current_state"].(string); ok {
		out.CurrentState = currentState
	}
	if whatHappened, ok := parsed["what_happened"].(string); ok {
		out.WhatHappened = whatHappened
	}
	if currentImpact, ok := parsed["current_impact"].(string); ok {
		out.CurrentImpact = currentImpact
	}
	if actionsTaken, ok := parsed["actions_taken"].(string); ok {
		out.ActionsTaken = actionsTaken
	}
	if confidence, ok := parsed["confidence"].(string); ok && confidence != "" {
		out.Confidence = confidence
	}
	if openQuestions, ok := parsed["open_questions"].([]interface{}); ok {
		out.OpenQuestions = toStringSlice(openQuestions)
	}
	if nextSteps, ok := parsed["next_steps"].([]interface{}); ok {
		out.NextSteps = toStringSlice(nextSteps)
	}
	if missingSources, ok := parsed["missing_sources"].([]interface{}); ok {
		out.MissingSources = toStringSlice(missingSources)
	}

	if out.WhatHappened == "" {
		out.WhatHappened = fmt.Sprint(parsed["summary"])
	}

	return out
}

func toStringSlice(values []interface{}) []string {
	result := make([]string, 0, len(values))
	for _, v := range values {
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}
	return result
}
