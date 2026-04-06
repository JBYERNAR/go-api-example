package postgresuser

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	domainuser "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/user"
	"github.com/lib/pq"
)

type repository struct {
	db *sql.DB
}

type userRow struct {
	ID        int64
	Email     string
	Name      string
	Role      string
	Photo     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func New(db *sql.DB) domainuser.Repository {
	if db == nil {
		panic("postgres user repository: nil db")
	}

	return &repository{db: db}
}

func (r *repository) GetByID(ctx context.Context, id int64) (domainuser.User, error) {
	const query = `
		SELECT id, email, name, role, photo, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var record userRow
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&record.ID,
		&record.Email,
		&record.Name,
		&record.Role,
		&record.Photo,
		&record.CreatedAt,
		&record.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainuser.User{}, domainuser.ErrNotFound
		}
		return domainuser.User{}, fmt.Errorf("postgres get user by id: %w", err)
	}

	return record.toDomain(), nil
}

func (r *repository) GetByEmail(ctx context.Context, email string) (domainuser.User, error) {
	const query = `
		SELECT id, email, name, role, photo, created_at, updated_at
		FROM users
		WHERE lower(email) = lower($1)
	`

	var record userRow
	if err := r.db.QueryRowContext(ctx, query, email).Scan(
		&record.ID,
		&record.Email,
		&record.Name,
		&record.Role,
		&record.Photo,
		&record.CreatedAt,
		&record.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainuser.User{}, domainuser.ErrNotFound
		}
		return domainuser.User{}, fmt.Errorf("postgres get user by email: %w", err)
	}

	return record.toDomain(), nil
}

func (r *repository) List(ctx context.Context, filter domainuser.Filter) ([]domainuser.User, error) {
	query := strings.TrimSpace(`
		SELECT id, email, name, role, photo, created_at, updated_at
		FROM users
		ORDER BY id
	`)

	args := make([]any, 0, 2)
	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		query += fmt.Sprintf("\nLIMIT $%d", len(args))
	}
	if filter.Offset > 0 {
		args = append(args, filter.Offset)
		query += fmt.Sprintf("\nOFFSET $%d", len(args))
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres list users: %w", err)
	}
	defer rows.Close()

	users := make([]domainuser.User, 0)
	for rows.Next() {
		var record userRow
		if err := rows.Scan(
			&record.ID,
			&record.Email,
			&record.Name,
			&record.Role,
			&record.Photo,
			&record.CreatedAt,
			&record.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres scan user row: %w", err)
		}
		users = append(users, record.toDomain())
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres iterate users: %w", err)
	}

	return users, nil
}

func (r *repository) Create(ctx context.Context, user domainuser.User) (domainuser.User, error) {
	const query = `
		INSERT INTO users (email, name, role, photo, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, email, name, role, photo, created_at, updated_at
	`

	var record userRow
	if err := r.db.QueryRowContext(
		ctx,
		query,
		user.Email,
		user.Name,
		string(user.Role),
		user.Photo,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(
		&record.ID,
		&record.Email,
		&record.Name,
		&record.Role,
		&record.Photo,
		&record.CreatedAt,
		&record.UpdatedAt,
	); err != nil {
		return domainuser.User{}, wrapUserError("postgres create user", err)
	}

	return record.toDomain(), nil
}

func (r *repository) Update(ctx context.Context, user domainuser.User) (domainuser.User, error) {
	const query = `
		UPDATE users
		SET email = $2,
		    name = $3,
		    role = $4,
		    photo = $5,
		    updated_at = $6
		WHERE id = $1
		RETURNING id, email, name, role, photo, created_at, updated_at
	`

	var record userRow
	if err := r.db.QueryRowContext(
		ctx,
		query,
		user.ID,
		user.Email,
		user.Name,
		string(user.Role),
		user.Photo,
		user.UpdatedAt,
	).Scan(
		&record.ID,
		&record.Email,
		&record.Name,
		&record.Role,
		&record.Photo,
		&record.CreatedAt,
		&record.UpdatedAt,
	); err != nil {
		return domainuser.User{}, wrapUserError("postgres update user", err)
	}

	return record.toDomain(), nil
}

func (r *repository) Delete(ctx context.Context, id int64) error {
	const query = `
		DELETE FROM users
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("postgres delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("postgres delete user rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return domainuser.ErrNotFound
	}

	return nil
}

func wrapUserError(prefix string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domainuser.ErrNotFound
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		return domainuser.ErrAlreadyExists
	}

	return fmt.Errorf("%s: %w", prefix, err)
}

func (r userRow) toDomain() domainuser.User {
	return domainuser.User{
		ID:        r.ID,
		Email:     r.Email,
		Name:      r.Name,
		Role:      domainuser.Role(r.Role),
		Photo:     r.Photo,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}
