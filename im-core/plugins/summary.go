package plugins

import (
	"context"
	"time"
)

type ContextEvent struct {
	Text       string
	Source     string
	EventType  string
	OccurredAt time.Time
}

type SummaryInput struct {
	IncidentID string
	Events     []ContextEvent
	Previous   *SummaryOutput
}

type SummaryOutput struct {
	Status         string
	CurrentState   string
	WhatHappened   string
	CurrentImpact  string
	ActionsTaken   string
	OpenQuestions  []string
	NextSteps      []string
	Confidence     string
	MissingSources []string
}

type SummaryPlugin interface {
	Name() string
	Generate(ctx context.Context, input *SummaryInput) (*SummaryOutput, error)
}
