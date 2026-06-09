package worker

import (
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/sprinklr/sprinklr-im/internal/summary/service"
)

type SummaryWorker struct {
	service *service.SummaryService
}

func NewSummaryWorker(s *service.SummaryService) *SummaryWorker {
	return &SummaryWorker{
		service: s,
	}
}

// ✅ Trigger runs async summary generation
func (w *SummaryWorker) Trigger(incidentID uuid.UUID) {

	go func() {
		ctx := context.Background()

		err := w.service.Generate(ctx, incidentID)
		if err != nil {
			log.Println("summary generation failed:", err)
			return
		}

		log.Println("summary generated successfully for incident:", incidentID)
	}()
}
