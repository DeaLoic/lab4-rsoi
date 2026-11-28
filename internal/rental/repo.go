package rental

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repo provides rental persistence.
type Repo struct {
	pool *pgxpool.Pool
}

// ErrNotFound is returned when a rental does not exist or belongs to another user.
var ErrNotFound = errors.New("rental not found")

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

type rentalRow struct {
	RentalUID  string
	Status     string
	CarUID     string
	PaymentUID string
	DateFrom   time.Time
	DateTo     time.Time
}

const rentalColumns = `rental_uid, status, car_uid, payment_uid, date_from, date_to`

func scanRow(row pgx.Row) (rentalRow, error) {
	var r rentalRow
	err := row.Scan(&r.RentalUID, &r.Status, &r.CarUID, &r.PaymentUID, &r.DateFrom, &r.DateTo)
	return r, err
}

func toAPI(r rentalRow) Rental {
	return Rental{
		RentalUID:  r.RentalUID,
		Status:     r.Status,
		DateFrom:   r.DateFrom.Format(time.DateOnly),
		DateTo:     r.DateTo.Format(time.DateOnly),
		CarUID:     r.CarUID,
		PaymentUID: r.PaymentUID,
	}
}

// Create inserts a new IN_PROGRESS rental and returns it.
func (r *Repo) Create(ctx context.Context, username, carUID, paymentUID string, dateFrom, dateTo time.Time) (Rental, error) {
	uid := uuid.NewString()
	rw, err := scanRow(r.pool.QueryRow(ctx,
		`INSERT INTO rental (rental_uid, username, payment_uid, car_uid, date_from, date_to, status)
		 VALUES ($1, $2, $3, $4, $5, $6, 'IN_PROGRESS')
		 RETURNING `+rentalColumns,
		uid, username, paymentUID, carUID, dateFrom, dateTo))
	if err != nil {
		return Rental{}, err
	}
	return toAPI(rw), nil
}

// List returns all rentals of the user ordered by creation time.
func (r *Repo) List(ctx context.Context, username string) ([]Rental, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+rentalColumns+` FROM rental WHERE username = $1 ORDER BY id`, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []Rental{}
	for rows.Next() {
		var rw rentalRow
		if err := rows.Scan(&rw.RentalUID, &rw.Status, &rw.CarUID, &rw.PaymentUID, &rw.DateFrom, &rw.DateTo); err != nil {
			return nil, err
		}
		items = append(items, toAPI(rw))
	}
	return items, rows.Err()
}

// GetByUID returns the user's rental or ErrNotFound.
func (r *Repo) GetByUID(ctx context.Context, rentalUID, username string) (Rental, error) {
	rw, err := scanRow(r.pool.QueryRow(ctx,
		`SELECT `+rentalColumns+` FROM rental WHERE rental_uid = $1 AND username = $2`,
		rentalUID, username))
	if errors.Is(err, pgx.ErrNoRows) {
		return Rental{}, ErrNotFound
	}
	if err != nil {
		return Rental{}, err
	}
	return toAPI(rw), nil
}

// SetStatus updates the rental status (FINISHED or CANCELED).
// Returns ErrNotFound if the rental does not exist or belongs to another user.
func (r *Repo) SetStatus(ctx context.Context, rentalUID, username, status string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE rental SET status = $3 WHERE rental_uid = $1 AND username = $2`,
		rentalUID, username, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
