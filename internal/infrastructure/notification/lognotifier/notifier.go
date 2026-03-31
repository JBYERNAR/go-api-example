package lognotifier

import (
	"context"
	"fmt"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
)

type notifier struct {
	logger logger.Logger
}

func New(log logger.Logger) domainorder.Notifier {
	if log == nil {
		log = logger.Nop{}
	}

	return &notifier{logger: log}
}

func (n *notifier) NotifyOrderCreated(_ context.Context, order domainorder.Order) error {
	n.logger.Info(fmt.Sprintf("Order #%d created for %s", order.ID, order.ClientName), "status", order.Status)
	return nil
}

func (n *notifier) NotifyStatusChanged(_ context.Context, order domainorder.Order) error {
	n.logger.Info(fmt.Sprintf("Order #%d is now %s", order.ID, order.Status))
	return nil
}
