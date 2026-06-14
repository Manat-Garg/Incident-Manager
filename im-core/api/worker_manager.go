package api

import (
	"context"

	"github.com/sprinklr/im-core/workers"
)

// WorkerManager is a safe wrapper exposed via api layer
type WorkerManager struct {
	internal *workers.WorkerManager
}

func NewWorkerManager() *WorkerManager {
	return &WorkerManager{
		internal: workers.NewWorkerManager(),
	}
}

func (w *WorkerManager) Register(worker workers.Worker) {
	w.internal.Register(worker)
}

func (w *WorkerManager) StartAll(ctx context.Context) {
	w.internal.StartAll(ctx)
}
