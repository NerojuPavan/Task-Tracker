package notifier

import (
	"context"
	"log"
	"time"

	"github.com/tasktracker/backend/internal/service"
)

type Worker struct {
	svc      *service.Service
	interval time.Duration
}

func New(svc *service.Service, interval time.Duration) *Worker {
	return &Worker{svc: svc, interval: interval}
}

func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.run(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.run(ctx)
		}
	}
}

func (w *Worker) run(ctx context.Context) {
	if err := w.svc.RunNotificationChecks(ctx); err != nil {
		log.Printf("notification check failed: %v", err)
	}
}
