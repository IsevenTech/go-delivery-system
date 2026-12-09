package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go-delivery-system/internal/model"
)

// PostgresStore persists orders in PostgreSQL.
type PostgresStore struct{ pool *pgxpool.Pool }

func NewPostgresStore(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 8
	cfg.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	// Create the current schema and safely upgrade the simple table that may
	// already have been created manually during local setup.
	statements := []string{
		`CREATE TABLE IF NOT EXISTS orders (
            id BIGSERIAL PRIMARY KEY,
            customer VARCHAR(100) NOT NULL,
            address VARCHAR(200) NOT NULL,
            status VARCHAR(20) NOT NULL DEFAULT 'pending',
            created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
        )`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS delivery_person VARCHAR(100) NOT NULL DEFAULT ''`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS payment_method VARCHAR(20) NOT NULL DEFAULT 'cash'`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS payment_status VARCHAR(20) NOT NULL DEFAULT 'pending'`,
		`ALTER TABLE orders ADD COLUMN IF NOT EXISTS amount_cents INTEGER NOT NULL DEFAULT 0`,
	}
	for _, statement := range statements {
		if _, err := pool.Exec(ctx, statement); err != nil {
			pool.Close()
			return nil, err
		}
	}
	return &PostgresStore{pool: pool}, nil
}

func (s *PostgresStore) Close() { s.pool.Close() }

func (s *PostgresStore) List() ([]model.Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := s.pool.Query(ctx, `SELECT id, customer, address, status, delivery_person, payment_method, payment_status, amount_cents FROM orders ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	orders := make([]model.Order, 0)
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.Customer, &o.Address, &o.Status, &o.DeliveryPerson, &o.PaymentMethod, &o.PaymentStatus, &o.AmountCents); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (s *PostgresStore) Create(order model.Order) (model.Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := s.pool.QueryRow(ctx, `INSERT INTO orders(customer,address,delivery_person,payment_method,payment_status,amount_cents) VALUES($1,$2,$3,$4,$5,$6) RETURNING id,status`, order.Customer, order.Address, order.DeliveryPerson, order.PaymentMethod, order.PaymentStatus, order.AmountCents).Scan(&order.ID, &order.Status)
	return order, err
}

func (s *PostgresStore) UpdateStatus(id int, status string) (model.Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var order model.Order
	err := s.pool.QueryRow(ctx, `UPDATE orders SET status=$1, updated_at=NOW() WHERE id=$2 RETURNING id,customer,address,status,delivery_person,payment_method,payment_status,amount_cents`, status, id).Scan(&order.ID, &order.Customer, &order.Address, &order.Status, &order.DeliveryPerson, &order.PaymentMethod, &order.PaymentStatus, &order.AmountCents)
	if err == pgx.ErrNoRows {
		return model.Order{}, ErrNotFound
	}
	return order, err
}

func (s *PostgresStore) UpdatePayment(id int, paymentStatus string) (model.Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var order model.Order
	err := s.pool.QueryRow(ctx, `UPDATE orders SET payment_status=$1, updated_at=NOW() WHERE id=$2 RETURNING id,customer,address,status,delivery_person,payment_method,payment_status,amount_cents`, paymentStatus, id).Scan(&order.ID, &order.Customer, &order.Address, &order.Status, &order.DeliveryPerson, &order.PaymentMethod, &order.PaymentStatus, &order.AmountCents)
	if err == pgx.ErrNoRows {
		return model.Order{}, ErrNotFound
	}
	return order, err
}
