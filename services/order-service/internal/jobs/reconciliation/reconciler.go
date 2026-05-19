// Package reconciliation runs a periodic worker that performs two passes:
//
//  1. Reconcile: fix orders left in PENDING after their payment was
//     already recorded as PAID (IPN tx aborted between the two writes).
//  2. Expire: cancel PENDING VNPay orders whose `expires_at` has elapsed
//     and release the reserved stock they were holding.
//
// Both passes run from the same ticker so we don't multiply goroutines
// or schedules.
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

// Run blocks until ctx is cancelled, firing one reconciliation+expire pass
// every `interval`. The first pass runs immediately on start so we don't
// have to wait a full interval after a service restart.
func (r *Reconciler) Run(ctx context.Context, interval time.Duration) {
	r.logger.Info("Reconciler started", logger.Attr("interval", interval.String()))
	r.runPass(ctx)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			r.logger.Info("Reconciler stopped")
			return
		case <-ticker.C:
			r.runPass(ctx)
		}
	}
}

// runPass executes both background passes sequentially under a single
// per-tick deadline.
func (r *Reconciler) runPass(ctx context.Context) {
	r.tickReconcile(ctx)
	r.tickExpire(ctx)
}

func (r *Reconciler) tickReconcile(ctx context.Context) {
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

func (r *Reconciler) tickExpire(ctx context.Context) {
	tickCtx, cancel := context.WithTimeout(ctx, tickTimeout)
	defer cancel()

	n, err := r.orderService.ExpirePendingOrders(tickCtx, defaultBatchLimit)
	if err != nil {
		r.logger.Error("Expire pass failed", logger.Attr("error", err))
		return
	}
	if n > 0 {
		r.logger.Info("Expired PENDING orders + released stock", logger.Attr("count", n))
	}
}
