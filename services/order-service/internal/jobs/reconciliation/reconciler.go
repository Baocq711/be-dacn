// Package reconciliation runs a periodic worker that closes the gap between
// payments.status=PAID and orders.status=PENDING — a desync that happens
// when the IPN tx aborts between the two writes. Without this loop, the
// customer sees a successful payment but a stuck order.
package reconciliation

import (
	"context"
	"time"

	orderV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
)

const (
	defaultBatchLimit int64 = 100
	// tickTimeout caps how long a single reconciliation pass may run so it
	// can never starve the next tick or block graceful shutdown.
	tickTimeout = 30 * time.Second
)

type Reconciler struct {
	orderService orderV1.Service
	logger       *logger.Logger
}

func NewReconciler(orderService orderV1.Service, log *logger.Logger) *Reconciler {
	return &Reconciler{
		orderService: orderService,
		logger:       log.WithComponent("Reconciler"),
	}
}

// Run blocks until ctx is cancelled, firing one reconciliation pass every
// `interval`. The first pass runs immediately on start so we don't have to
// wait a full interval after a service restart.
func (r *Reconciler) Run(ctx context.Context, interval time.Duration) {
	r.logger.Info("Reconciler started", logger.Attr("interval", interval.String()))
	r.tick(ctx)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			r.logger.Info("Reconciler stopped")
			return
		case <-ticker.C:
			r.tick(ctx)
		}
	}
}

func (r *Reconciler) tick(ctx context.Context) {
	tickCtx, cancel := context.WithTimeout(ctx, tickTimeout)
	defer cancel()

	n, err := r.orderService.ReconcilePendingWithPaid(tickCtx, defaultBatchLimit)
	if err != nil {
		r.logger.Error("Reconciliation pass failed", logger.Attr("error", err))
		return
	}
	if n > 0 {
		r.logger.Info("Reconciled orders PENDING→CONFIRMED", logger.Attr("count", n))
	}
}
