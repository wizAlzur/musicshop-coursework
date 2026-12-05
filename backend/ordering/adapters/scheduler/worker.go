package scheduler

import (
	"context"
	"time"

	"musicshop/ordering/core"
)

func Run(ctx context.Context, service core.Reconciler, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.Reconcile(ctx)
		}
	}
}
