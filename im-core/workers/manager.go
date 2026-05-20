package workers

import (
	"context"
	"log/slog"
	"sync"
)

type WorkerManager struct {
	workers []Worker
}

func NewWorkerManager() *WorkerManager {
	return &WorkerManager{
		workers: []Worker{},
	}
}

func (m *WorkerManager) Register(w Worker) {
	m.workers = append(m.workers, w)
}

func (m *WorkerManager) StartAll(ctx context.Context) {
	var wg sync.WaitGroup

	for _, worker := range m.workers {
		wg.Add(1)

		go func(w Worker) {
			defer wg.Done()

			slog.Info(
				"starting worker",
				"worker",
				w.Name(),
			)

			w.Start(ctx)

			slog.Info(
				"worker stopped",
				"worker",
				w.Name(),
			)
		}(worker)
	}

	<-ctx.Done()

	slog.Info("worker manager shutting down")

	wg.Wait()
}
