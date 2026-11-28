package cars

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repo provides car persistence.
type Repo struct {
	pool *pgxpool.Pool
}

// ErrNotFound is returned when a car does not exist.
var ErrNotFound = errors.New("car not found")

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

const carColumns = `car_uid, brand, model, registration_number, power, price, type, availability`

func scanCar(row pgx.Row) (Car, error) {
	var c Car
	var power pgtype.Int4
	var typ pgtype.Text
	err := row.Scan(&c.CarUID, &c.Brand, &c.Model, &c.RegistrationNumber,
		&power, &c.Price, &typ, &c.Available)
	if err != nil {
		return Car{}, err
	}
	if power.Valid {
		v := int(power.Int32)
		c.Power = &v
	}
	if typ.Valid {
		s := typ.String
		c.Type = &s
	}
	return c, nil
}

// List returns a page of cars. If showAll is false, reserved cars are hidden.
func (r *Repo) List(ctx context.Context, page, size int, showAll bool) ([]Car, int, error) {
	where := ""
	if !showAll {
		where = ` WHERE availability = true`
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM cars`+where).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT `+carColumns+` FROM cars`+where+` ORDER BY id LIMIT $1 OFFSET $2`,
		size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []Car{}
	for rows.Next() {
		c, err := scanCar(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, c)
	}
	return items, total, rows.Err()
}

// GetByUID returns a car by its UUID or pgx.ErrNoRows.
func (r *Repo) GetByUID(ctx context.Context, carUID string) (Car, error) {
	return scanCar(r.pool.QueryRow(ctx,
		`SELECT `+carColumns+` FROM cars WHERE car_uid = $1`, carUID))
}

// SetAvailability marks the car as available or reserved.
// Returns ErrNotFound if the car does not exist.
func (r *Repo) SetAvailability(ctx context.Context, carUID string, available bool) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE cars SET availability = $2 WHERE car_uid = $1`, carUID, available)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
