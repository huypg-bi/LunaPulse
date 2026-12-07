package cycle

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lunapulse/server/internal/platform/dates"
)

// ErrNotFound means the period does not exist for this user.
var ErrNotFound = errors.New("cycle not found")

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

// List returns all periods of a user, oldest first.
func (r *Repository) List(ctx context.Context, userID string) ([]Cycle, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id::text, start_date, end_date FROM cycles WHERE user_id = $1 ORDER BY start_date`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Cycle, error) {
		var c Cycle
		var start time.Time
		var end *time.Time
		if err := row.Scan(&c.ID, &start, &end); err != nil {
			return c, err
		}
		c.StartDate = dates.Of(start)
		if end != nil {
			d := dates.Of(*end)
			c.EndDate = &d
		}
		return c, nil
	})
}

func (r *Repository) Insert(ctx context.Context, userID string, start dates.Date, end *dates.Date) error {
	var endTime *time.Time
	if end != nil {
		t := end.Time()
		endTime = &t
	}
	_, err := r.db.Exec(ctx,
		`INSERT INTO cycles (user_id, start_date, end_date) VALUES ($1, $2, $3)`,
		userID, start.Time(), endTime)
	return err
}

// SetEnd sets or clears (nil) the last bleeding day of a period.
func (r *Repository) SetEnd(ctx context.Context, userID, id string, end *dates.Date) error {
	var endTime *time.Time
	if end != nil {
		t := end.Time()
		endTime = &t
	}
	tag, err := r.db.Exec(ctx,
		`UPDATE cycles SET end_date = $3 WHERE user_id = $1 AND id::text = $2`, userID, id, endTime)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// Update replaces both dates of a period; a nil end means "not recorded".
func (r *Repository) Update(ctx context.Context, userID, id string, start dates.Date, end *dates.Date) error {
	var endTime *time.Time
	if end != nil {
		t := end.Time()
		endTime = &t
	}
	tag, err := r.db.Exec(ctx,
		`UPDATE cycles SET start_date = $3, end_date = $4 WHERE user_id = $1 AND id::text = $2`,
		userID, id, start.Time(), endTime)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *Repository) Delete(ctx context.Context, userID, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM cycles WHERE user_id = $1 AND id::text = $2`, userID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
