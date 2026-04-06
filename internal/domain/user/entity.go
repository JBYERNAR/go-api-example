package user

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type User struct {
	ID        int64
	Email     string
	Name      string
	Role      Role
	Photo     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

var (
	ErrNotFound      = errors.New("user: not found")
	ErrAlreadyExists = errors.New("user: already exists")
	ErrInvalidData   = errors.New("user: invalid data")
)

func (r Role) IsValid() bool {
	switch r {
	case RoleAdmin, RoleUser:
		return true
	default:
		return false
	}
}

func (u User) Validate() error {
	switch {
	case strings.TrimSpace(u.Email) == "":
		return fmt.Errorf("%w: email is required", ErrInvalidData)
	case !strings.Contains(u.Email, "@"):
		return fmt.Errorf("%w: email is invalid", ErrInvalidData)
	case strings.TrimSpace(u.Name) == "":
		return fmt.Errorf("%w: name is required", ErrInvalidData)
	case !u.Role.IsValid():
		return fmt.Errorf("%w: role is invalid", ErrInvalidData)
	default:
		return nil
	}
}
