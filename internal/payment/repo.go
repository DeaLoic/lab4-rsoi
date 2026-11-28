package payment

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repo provides payment persistence.
type Repo struct {
	pool *pgxpool.Pool
}

// ErrNotFound is returned when a payment does not exist.
var ErrNotFound = errors.New("payment not found")

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// Create inserts a new PAID payment with a generated UUID.
func (r *Repo) Create(ctx context.Context, price int) (Payment, error) {
	p := Payment{
		PaymentUID: uuid.NewString(),
		Status:     "PAID",
		Price:      price,
	}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO payment (payment_uid, status, price)
		 VALUES ($1, $2, $3)
		 RETURNING payment_uid, status, price`,
		p.PaymentUID, p.Status, p.Price).
		Scan(&p.PaymentUID, &p.Status, &p.Price)
	return p, err
}

// GetByUID returns a payment by its UUID or pgx.ErrNoRows.
func (r *Repo) GetByUID(ctx context.Context, paymentUID string) (Payment, error) {
	var p Payment
	err := r.pool.QueryRow(ctx,
		`SELECT payment_uid, status, price FROM payment WHERE payment_uid = $1`, paymentUID).
		Scan(&p.PaymentUID, &p.Status, &p.Price)
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, ErrNotFound
	}
	return p, err
}

// Cancel marks the payment as CANCELED.
// Returns ErrNotFound if the payment does not exist.
func (r *Repo) Cancel(ctx context.Context, paymentUID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE payment SET status = 'CANCELED' WHERE payment_uid = $1`, paymentUID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
