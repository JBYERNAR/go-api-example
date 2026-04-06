package inmemoryevent

import (
	"context"
	"testing"
	"time"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
)

func TestBusDispatchesPublishedEventsToSubscribers(t *testing.T) {
	t.Parallel()

	bus := New(1, logger.Nop{})
	handler := &spyHandler{events: make(chan domainorder.Event, 1)}
	bus.Subscribe(domainorder.EventNameOrderCreated, handler)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	bus.Start(ctx)
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), time.Second)
		defer shutdownCancel()
		_ = bus.Shutdown(shutdownCtx)
	}()

	if err := bus.Publish(ctx, domainorder.OrderCreatedEvent{Order: domainorder.Order{ID: 1}}); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	select {
	case event := <-handler.events:
		if _, ok := event.(domainorder.OrderCreatedEvent); !ok {
			t.Fatalf("handled event type = %T, want %T", event, domainorder.OrderCreatedEvent{})
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event dispatch")
	}
}

type spyHandler struct {
	events chan domainorder.Event
}

func (h *spyHandler) Handle(_ context.Context, event domainorder.Event) error {
	h.events <- event
	return nil
}
