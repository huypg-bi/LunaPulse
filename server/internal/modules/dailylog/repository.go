package dailylog

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lunapulse/server/internal/platform/dates"
)

// ErrNotFound means there is no check-in on that day.
var ErrNotFound = errors.New("check-in not found")

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

const columns = `log_date, lifestyle, flow, ovulation_signals, body_state, note, supplement_taken, supplements`

// ListSince returns check-ins on or after from, oldest first.
func (r *Repository) ListSince(ctx context.Context, userID string, from dates.Date) ([]Log, error) {
	return r.query(ctx,
		`SELECT `+columns+` FROM daily_logs WHERE user_id = $1 AND log_date >= $2 ORDER BY log_date`,
		userID, from.Time())
}

// ListBetween returns check-ins from from to to, both included, oldest first.
func (r *Repository) ListBetween(ctx context.Context, userID string, from, to dates.Date) ([]Log, error) {
	return r.query(ctx,
		`SELECT `+columns+` FROM daily_logs WHERE user_id = $1 AND log_date BETWEEN $2 AND $3 ORDER BY log_date`,
		userID, from.Time(), to.Time())
}

func (r *Repository) query(ctx context.Context, sql string, args ...any) ([]Log, error) {
	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Log, error) {
		var l Log
		var d time.Time
		err := row.Scan(&d, &l.Lifestyle, &l.Flow, &l.OvulationSignals, &l.BodyState, &l.Note, &l.SupplementTaken, &l.Supplements)
		l.Date = dates.Of(d)
		return l, err
	})
}

// Upsert replaces the check-in for that day.
func (r *Repository) Upsert(ctx context.Context, userID string, l Log) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO daily_logs (user_id, log_date, lifestyle, flow, ovulation_signals, body_state, note, supplement_taken, supplements)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 ON CONFLICT (user_id, log_date) DO UPDATE SET
		   lifestyle = EXCLUDED.lifestyle,
		   flow = EXCLUDED.flow,
		   ovulation_signals = EXCLUDED.ovulation_signals,
		   body_state = EXCLUDED.body_state,
		   note = EXCLUDED.note,
		   supplement_taken = EXCLUDED.supplement_taken,
		   supplements = EXCLUDED.supplements,
		   updated_at = now()`,
		userID, l.Date.Time(), nonNil(l.Lifestyle), l.Flow, nonNil(l.OvulationSignals), l.BodyState, l.Note,
		l.SupplementTaken, nonNil(l.Supplements))
	return err
}

// Delete removes the check-in of one day.
func (r *Repository) Delete(ctx context.Context, userID string, date dates.Date) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM daily_logs WHERE user_id = $1 AND log_date = $2`, userID, date.Time())
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
