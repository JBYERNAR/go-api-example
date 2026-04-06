package worker

import (
	"context"
	"testing"
	"time"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
	orderuc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/order"
)

func TestStuckOrdersCheckerLogsWarningsForFoundOrders(t *testing.T) {
	t.Parallel()

	log := &spyLogger{}
	checker := NewStuckOrdersChecker(stubFinder{
		orders: []domainorder.Order{
			{ID: 1, Status: domainorder.StatusInProgress, UpdatedAt: time.Now().UTC()},
		},
	}, log, time.Hour)

	if err := checker.Check(context.Background()); err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if log.warns != 1 {
		t.Fatalf("Warn() calls = %d, want 1", log.warns)
	}
}

type stubFinder struct {
	orders []domainorder.Order
}

func (s stubFinder) FindStuck(_ context.Context, _ orderuc.FindStuckOrders) ([]domainorder.Order, error) {
	return s.orders, nil
}

type spyLogger struct {
	logger.Nop
	warns int
}

func (s *spyLogger) Warn(string, ...any) {
	s.warns++
}
