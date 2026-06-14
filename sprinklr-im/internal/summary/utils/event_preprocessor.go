package utils

import (
	"regexp"
	"strings"

	"github.com/sprinklr/im-core/models"
)

var htmlRegex = regexp.MustCompile(`<.*?>`)
var timeRegex = regexp.MustCompile(`[0-9]{2}:[0-9]{2}:[0-9]{2}`)

func ProcessEvents(events []models.ContextEvent) []models.ContextEvent {

	processed := make([]models.ContextEvent, 0, len(events))

	for _, e := range events {

		text := e.Text

		if e.Source == "teams" && e.EventType == "transcript" {
			text = cleanTranscript(text)
		}

		e.Text = text
		processed = append(processed, e)
	}

	return processed
}

func cleanTranscript(text string) string {
	text = htmlRegex.ReplaceAllString(text, "")
	text = timeRegex.ReplaceAllString(text, "")
	text = strings.ReplaceAll(text, "WEBVTT", "")
	return strings.TrimSpace(text)
}
