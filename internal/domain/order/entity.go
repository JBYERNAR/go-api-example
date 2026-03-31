package order

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Status string

const (
	StatusNew        Status = "NEW"
	StatusPickedUp   Status = "PICKED_UP"
	StatusInProgress Status = "IN_PROGRESS"
	StatusReady      Status = "READY"
	StatusDelivered  Status = "DELIVERED"
)

type Order struct {
	ID         int64
	ClientName string
	Phone      string
	Address    string
	Status     Status
	Price      int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

var (
	ErrNotFound          = errors.New("order: not found")
	ErrInvalidData       = errors.New("order: invalid data")
	ErrInvalidTransition = errors.New("order: invalid status transition")
)

func (s Status) IsValid() bool {
	switch s {
	case StatusNew, StatusPickedUp, StatusInProgress, StatusReady, StatusDelivered:
		return true
	default:
		return false
	}
}

func (o Order) Validate() error {
	switch {
	case strings.TrimSpace(o.ClientName) == "":
		return fmt.Errorf("%w: client name is required", ErrInvalidData)
	case strings.TrimSpace(o.Phone) == "":
		return fmt.Errorf("%w: phone is required", ErrInvalidData)
	case strings.TrimSpace(o.Address) == "":
		return fmt.Errorf("%w: address is required", ErrInvalidData)
	case o.Price <= 0:
		return fmt.Errorf("%w: price must be positive", ErrInvalidData)
	case !o.Status.IsValid():
		return fmt.Errorf("%w: unsupported status %q", ErrInvalidData, o.Status)
	default:
		return nil
	}
}

func (o Order) CanTransitionTo(next Status) bool {
	switch o.Status {
	case StatusNew:
		return next == StatusPickedUp
	case StatusPickedUp:
		return next == StatusInProgress
	case StatusInProgress:
		return next == StatusReady
	case StatusReady:
		return next == StatusDelivered
	default:
		return false
	}
}

func (o *Order) TransitionTo(next Status, updatedAt time.Time) error {
	if !next.IsValid() {
		return fmt.Errorf("%w: unsupported status %q", ErrInvalidData, next)
	}
	if !o.CanTransitionTo(next) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, o.Status, next)
	}
	o.Status = next
	o.UpdatedAt = updatedAt
	return nil
}
