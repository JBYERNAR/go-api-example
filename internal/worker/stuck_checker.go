package worker

import (
	"context"
	"time"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
	orderuc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/order"
)

type StuckOrdersFinder interface {
	FindStuck(ctx context.Context, input orderuc.FindStuckOrders) ([]domainorder.Order, error)
}

type StuckOrdersChecker struct {
	finder    StuckOrdersFinder
	logger    logger.Logger
	olderThan time.Duration
}

func NewStuckOrdersChecker(finder StuckOrdersFinder, log logger.Logger, olderThan time.Duration) *StuckOrdersChecker {
	if log == nil {
		log = logger.Nop{}
	}

	return &StuckOrdersChecker{
		finder:    finder,
		logger:    log,
		olderThan: olderThan,
	}
}

func (c *StuckOrdersChecker) Start(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := c.Check(ctx); err != nil {
					c.logger.Error("check stuck orders failed", "err", err)
				}
			}
		}
	}()
}

func (c *StuckOrdersChecker) Check(ctx context.Context) error {
	orders, err := c.finder.FindStuck(ctx, orderuc.FindStuckOrders{OlderThan: c.olderThan})
	if err != nil {
		return err
	}

	for _, order := range orders {
		c.logger.Warn("stuck order detected", "order_id", order.ID, "status", order.Status, "updated_at", order.UpdatedAt)
	}

	return nil
}
