package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"order-management/model"
)

type OrderRepository interface {
	Create(ctx context.Context, order *model.Order) (*model.Order, error)
	GetByID(ctx context.Context, id int) (*model.Order, error)
	ListAll(ctx context.Context) ([]*model.Order, error)
	UpdateStatus(ctx context.Context, id int, status model.OrderStatus) (*model.Order, error)
}

type sqlOrderRepository struct {
	db *sql.DB
}

func NewSQLOrderRepository(db *sql.DB) OrderRepository {
	return &sqlOrderRepository{db: db}
}

func (r *sqlOrderRepository) Create(ctx context.Context, order *model.Order) (*model.Order, error) {
	query := `
		INSERT INTO orders (customer_id, product_id, quantity, total_amount, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	err := r.db.QueryRowContext(
		ctx,
		query,
		order.CustomerID,
		order.ProductID,
		order.Quantity,
		order.TotalAmount,
		order.Status,
		order.CreatedAt,
	).Scan(&order.ID)

	if err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}
	return order, nil
}

func (r *sqlOrderRepository) GetByID(ctx context.Context, id int) (*model.Order, error) {
	query := `
		SELECT id, customer_id, product_id, quantity, total_amount, status, created_at
		FROM orders
		WHERE id = $1
	`
	var order model.Order
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&order.ID,
		&order.CustomerID,
		&order.ProductID,
		&order.Quantity,
		&order.TotalAmount,
		&order.Status,
		&order.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("order with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to fetch order: %w", err)
	}
	return &order, nil
}

func (r *sqlOrderRepository) ListAll(ctx context.Context) ([]*model.Order, error) {
	query := `
		SELECT id, customer_id, product_id, quantity, total_amount, status, created_at
		FROM orders
		ORDER BY id ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query orders: %w", err)
	}
	defer rows.Close()

	var orders []*model.Order
	for rows.Next() {
		var order model.Order
		if err := rows.Scan(
			&order.ID,
			&order.CustomerID,
			&order.ProductID,
			&order.Quantity,
			&order.TotalAmount,
			&order.Status,
			&order.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan order row: %w", err)
		}
		orders = append(orders, &order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return orders, nil
}

func (r *sqlOrderRepository) UpdateStatus(ctx context.Context, id int, status model.OrderStatus) (*model.Order, error) {
	// 1. Fetch current order to check current status
	currentOrder, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if currentOrder.Status == model.StatusCancelled {
		return nil, fmt.Errorf("cannot update status of a cancelled order")
	}

	// 2. Execute SQL Update
	query := `
		UPDATE orders
		SET status = $1
		WHERE id = $2
	`
	res, err := r.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update order status: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, fmt.Errorf("order with id %d not found", id)
	}

	currentOrder.Status = status
	return currentOrder, nil
}