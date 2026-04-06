package postgresorder

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
)

type repository struct {
	db *sql.DB
}

type orderRow struct {
	ID         int64
	ClientName string
	Phone      string
	Address    string
	Status     string
	Price      int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func New(db *sql.DB) domainorder.Repository {
	if db == nil {
		panic("postgres order repository: nil db")
	}

	return &repository{db: db}
}

func (r *repository) GetByID(ctx context.Context, id int64) (domainorder.Order, error) {
	const query = `
		SELECT id, client_name, phone, address, status, price, created_at, updated_at
		FROM orders
		WHERE id = $1
	`

	var record orderRow
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&record.ID,
		&record.ClientName,
		&record.Phone,
		&record.Address,
		&record.Status,
		&record.Price,
		&record.CreatedAt,
		&record.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainorder.Order{}, domainorder.ErrNotFound
		}
		return domainorder.Order{}, fmt.Errorf("postgres get order by id: %w", err)
	}

	return record.toDomain(), nil
}

func (r *repository) List(ctx context.Context, filter domainorder.ListFilter) ([]domainorder.Order, error) {
	query, args := buildListQuery(filter)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres list orders: %w", err)
	}
	defer rows.Close()

	orders := make([]domainorder.Order, 0)
	for rows.Next() {
		var record orderRow
		if err := rows.Scan(
			&record.ID,
			&record.ClientName,
			&record.Phone,
			&record.Address,
			&record.Status,
			&record.Price,
			&record.CreatedAt,
			&record.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres scan order row: %w", err)
		}
		orders = append(orders, record.toDomain())
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres iterate orders: %w", err)
	}

	return orders, nil
}

func (r *repository) Create(ctx context.Context, order domainorder.Order) (domainorder.Order, error) {
	const query = `
		INSERT INTO orders (client_name, phone, address, status, price, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, client_name, phone, address, status, price, created_at, updated_at
	`

	var record orderRow
	if err := r.db.QueryRowContext(
		ctx,
		query,
		order.ClientName,
		order.Phone,
		order.Address,
		string(order.Status),
		order.Price,
		order.CreatedAt,
		order.UpdatedAt,
	).Scan(
		&record.ID,
		&record.ClientName,
		&record.Phone,
		&record.Address,
		&record.Status,
		&record.Price,
		&record.CreatedAt,
		&record.UpdatedAt,
	); err != nil {
		return domainorder.Order{}, fmt.Errorf("postgres create order: %w", err)
	}

	return record.toDomain(), nil
}

func (r *repository) Update(ctx context.Context, order domainorder.Order) (domainorder.Order, error) {
	const query = `
		UPDATE orders
		SET client_name = $2,
		    phone = $3,
		    address = $4,
		    status = $5,
		    price = $6,
		    updated_at = $7
		WHERE id = $1
		RETURNING id, client_name, phone, address, status, price, created_at, updated_at
	`

	var record orderRow
	if err := r.db.QueryRowContext(
		ctx,
		query,
		order.ID,
		order.ClientName,
		order.Phone,
		order.Address,
		string(order.Status),
		order.Price,
		order.UpdatedAt,
	).Scan(
		&record.ID,
		&record.ClientName,
		&record.Phone,
		&record.Address,
		&record.Status,
		&record.Price,
		&record.CreatedAt,
		&record.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainorder.Order{}, domainorder.ErrNotFound
		}
		return domainorder.Order{}, fmt.Errorf("postgres update order: %w", err)
	}

	return record.toDomain(), nil
}

func buildListQuery(filter domainorder.ListFilter) (string, []any) {
	base := `
		SELECT id, client_name, phone, address, status, price, created_at, updated_at
		FROM orders
	`

	conditions := make([]string, 0, 2)
	args := make([]any, 0, 4)

	if filter.Status != nil {
		args = append(args, string(*filter.Status))
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if filter.UpdatedBefore != nil {
		args = append(args, *filter.UpdatedBefore)
		conditions = append(conditions, fmt.Sprintf("updated_at < $%d", len(args)))
	}

	query := strings.TrimSpace(base)
	if len(conditions) > 0 {
		query += "\nWHERE " + strings.Join(conditions, " AND ")
	}
	query += "\nORDER BY id"

	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		query += fmt.Sprintf("\nLIMIT $%d", len(args))
	}
	if filter.Offset > 0 {
		args = append(args, filter.Offset)
		query += fmt.Sprintf("\nOFFSET $%d", len(args))
	}

	return query, args
}

func (r orderRow) toDomain() domainorder.Order {
	return domainorder.Order{
		ID:         r.ID,
		ClientName: r.ClientName,
		Phone:      r.Phone,
		Address:    r.Address,
		Status:     domainorder.Status(r.Status),
		Price:      r.Price,
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
	}
}
