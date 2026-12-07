package dailylog

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lunapulse/server/internal/platform/dates"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

// ListSince returns check-ins on or after from, oldest first.
func (r *Repository) ListSince(ctx context.Context, userID string, from dates.Date) ([]Log, error) {
	rows, err := r.db.Query(ctx,
		`SELECT log_date, lifestyle, flow, ovulation_signals, body_state, note
		   FROM daily_logs WHERE user_id = $1 AND log_date >= $2 ORDER BY log_date`,
		userID, from.Time())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Log, error) {
		var l Log
		var d time.Time
		err := row.Scan(&d, &l.Lifestyle, &l.Flow, &l.OvulationSignals, &l.BodyState, &l.Note)
		l.Date = dates.Of(d)
		return l, err
	})
}

// Upsert replaces the check-in for that day.
func (r *Repository) Upsert(ctx context.Context, userID string, l Log) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO daily_logs (user_id, log_date, lifestyle, flow, ovulation_signals, body_state, note)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (user_id, log_date) DO UPDATE SET
		   lifestyle = EXCLUDED.lifestyle,
		   flow = EXCLUDED.flow,
		   ovulation_signals = EXCLUDED.ovulation_signals,
		   body_state = EXCLUDED.body_state,
		   note = EXCLUDED.note,
		   updated_at = now()`,
		userID, l.Date.Time(), nonNil(l.Lifestyle), l.Flow, nonNil(l.OvulationSignals), l.BodyState, l.Note)
	return err
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
