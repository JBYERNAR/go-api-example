package postgresuser

import (
	"context"
	"errors"
	"testing"
	"time"

	domainuser "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/user"
	"github.com/JBYERNAR/go-clean-architecture-example/internal/infrastructure/postgres/postgrestest"
	"github.com/lib/pq"
)

func TestRepositoryCreateMapsUniqueViolation(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 31, 18, 0, 0, 0, time.UTC)
	user := domainuser.User{
		Email:     "john@example.com",
		Name:      "John",
		Role:      domainuser.RoleUser,
		Photo:     "users/1/photo.png",
		CreatedAt: now,
		UpdatedAt: now,
	}

	stub, err := postgrestest.Open(postgrestest.Script{
		Queries: []postgrestest.QueryExpectation{
			{
				SQL: `
					INSERT INTO users (email, name, role, photo, created_at, updated_at)
					VALUES ($1, $2, $3, $4, $5, $6)
					RETURNING id, email, name, role, photo, created_at, updated_at
				`,
				Args: []any{user.Email, user.Name, string(user.Role), user.Photo, user.CreatedAt, user.UpdatedAt},
				Err:  &pq.Error{Code: "23505"},
			},
		},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer func() {
		if err := stub.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	}()

	repo := New(stub.DB)
	_, err = repo.Create(context.Background(), user)
	if !errors.Is(err, domainuser.ErrAlreadyExists) {
		t.Fatalf("Create() error = %v, want ErrAlreadyExists", err)
	}
}

func TestRepositoryDeleteMapsNotFound(t *testing.T) {
	t.Parallel()

	stub, err := postgrestest.Open(postgrestest.Script{
		Execs: []postgrestest.ExecExpectation{
			{
				SQL: `
					DELETE FROM users
					WHERE id = $1
				`,
				Args:         []any{int64(77)},
				RowsAffected: 0,
			},
		},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer func() {
		if err := stub.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	}()

	repo := New(stub.DB)
	err = repo.Delete(context.Background(), 77)
	if !errors.Is(err, domainuser.ErrNotFound) {
		t.Fatalf("Delete() error = %v, want ErrNotFound", err)
	}
}

func TestRepositoryListMapsRows(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 31, 19, 0, 0, 0, time.UTC)

	stub, err := postgrestest.Open(postgrestest.Script{
		Queries: []postgrestest.QueryExpectation{
			{
				SQL: `
					SELECT id, email, name, role, photo, created_at, updated_at
					FROM users
					ORDER BY id
					LIMIT $1
					OFFSET $2
				`,
				Args: []any{2, 1},
				Columns: []string{
					"id",
					"email",
					"name",
					"role",
					"photo",
					"created_at",
					"updated_at",
				},
				Rows: [][]any{
					{int64(5), "john@example.com", "John", string(domainuser.RoleAdmin), "users/5/photo.png", now.Add(-time.Hour), now},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer func() {
		if err := stub.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	}()

	repo := New(stub.DB)
	users, err := repo.List(context.Background(), domainuser.Filter{Limit: 2, Offset: 1})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("List() len = %d, want 1", len(users))
	}
	if users[0].ID != 5 || users[0].Role != domainuser.RoleAdmin {
		t.Fatalf("List() item = %+v, want ID 5 and role admin", users[0])
	}
}
