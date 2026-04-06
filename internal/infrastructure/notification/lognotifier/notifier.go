package lognotifier

import (
	"context"
	"fmt"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
)

type handler struct {
	logger logger.Logger
}

func New(log logger.Logger) domainorder.EventHandler {
	if log == nil {
		log = logger.Nop{}
	}

	return &handler{logger: log}
}

func (h *handler) Handle(_ context.Context, event domainorder.Event) error {
	switch e := event.(type) {
	case domainorder.OrderCreatedEvent:
		h.logger.Info(fmt.Sprintf("Order #%d created for %s", e.Order.ID, e.Order.ClientName), "status", e.Order.Status)
	case domainorder.OrderStatusUpdatedEvent:
		h.logger.Info(fmt.Sprintf("Order #%d is now %s", e.Order.ID, e.Order.Status))
	}
	return nil
}
