package summary

import (
	"context"
	"strings"

	"github.com/sprinklr/im-core/plugins"
)

type Plugin struct{}

func NewPlugin() *Plugin {
	return &Plugin{}
}

func (p *Plugin) Name() string {
	return "default-summary"
}

// ✅ Core implementation (Phase 1: simple rule-based summary)
func (p *Plugin) Generate(
	ctx context.Context,
	input *plugins.SummaryInput,
) (*plugins.SummaryOutput, error) {

	var parts []string

	for _, e := range input.Events {
		if e.Text != "" {
			parts = append(parts, e.Text)
		}
	}

	combined := strings.Join(parts, "\n")

	return &plugins.SummaryOutput{
		WhatHappened: combined,
		Confidence:   "low", // initial version
	}, nil
}
