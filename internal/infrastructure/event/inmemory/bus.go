package inmemoryevent

import (
	"context"
	"errors"
	"sync"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
)

var ErrStopped = errors.New("event bus stopped")

type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]domainorder.EventHandler
	queue    chan domainorder.Event
	stopped  chan struct{}
	wg       sync.WaitGroup
	logger   logger.Logger
	once     sync.Once
}

func New(buffer int, log logger.Logger) *Bus {
	if buffer <= 0 {
		buffer = 64
	}
	if log == nil {
		log = logger.Nop{}
	}

	return &Bus{
		handlers: make(map[string][]domainorder.EventHandler),
		queue:    make(chan domainorder.Event, buffer),
		stopped:  make(chan struct{}),
		logger:   log,
	}
}

func (b *Bus) Subscribe(eventName string, handler domainorder.EventHandler) {
	if handler == nil {
		return
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventName] = append(b.handlers[eventName], handler)
}

func (b *Bus) Publish(ctx context.Context, event domainorder.Event) error {
	select {
	case <-b.stopped:
		return ErrStopped
	default:
	}

	select {
	case b.queue <- event:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-b.stopped:
		return ErrStopped
	}
}

func (b *Bus) Start(ctx context.Context) {
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		for {
			select {
			case event := <-b.queue:
				b.dispatch(ctx, event)
			case <-ctx.Done():
				b.drain(ctx)
				return
			case <-b.stopped:
				b.drain(ctx)
				return
			}
		}
	}()
}

func (b *Bus) Shutdown(ctx context.Context) error {
	b.once.Do(func() {
		close(b.stopped)
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		b.wg.Wait()
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (b *Bus) dispatch(ctx context.Context, event domainorder.Event) {
	b.mu.RLock()
	handlers := append([]domainorder.EventHandler(nil), b.handlers[event.EventName()]...)
	b.mu.RUnlock()

	for _, handler := range handlers {
		if err := handler.Handle(ctx, event); err != nil {
			b.logger.Error("event handler failed", "event", event.EventName(), "err", err)
		}
	}
}

func (b *Bus) drain(ctx context.Context) {
	for {
		select {
		case event := <-b.queue:
			b.dispatch(ctx, event)
		default:
			return
		}
	}
}
