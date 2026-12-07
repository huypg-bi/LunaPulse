package reminder

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lunapulse/server/internal/platform/dates"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

func (r *Repository) timeOf(ctx context.Context, userID string) (string, error) {
	var at string
	err := r.db.QueryRow(ctx,
		`SELECT to_char(remind_at, 'HH24:MI') FROM reminders WHERE user_id = $1`, userID).Scan(&at)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return at, err
}

func (r *Repository) save(ctx context.Context, userID string, sub Subscription, at string, sentOn *dates.Date) error {
	var sent *time.Time
	if sentOn != nil {
		t := sentOn.Time()
		sent = &t
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// One browser keeps its push address when it starts a new diary.
	if _, err := tx.Exec(ctx, `DELETE FROM reminders WHERE endpoint = $1 AND user_id <> $2`, sub.Endpoint, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO reminders (user_id, endpoint, p256dh, auth, remind_at, last_sent_on)
		 VALUES ($1, $2, $3, $4, $5::text::time, $6)
		 ON CONFLICT (user_id) DO UPDATE SET
		   endpoint = EXCLUDED.endpoint,
		   p256dh = EXCLUDED.p256dh,
		   auth = EXCLUDED.auth,
		   remind_at = EXCLUDED.remind_at,
		   -- never remind twice on one day
		   last_sent_on = GREATEST(reminders.last_sent_on, EXCLUDED.last_sent_on)`,
		userID, sub.Endpoint, sub.Keys.P256dh, sub.Keys.Auth, at, sent); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) delete(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM reminders WHERE user_id = $1`, userID)
	return err
}

func (r *Repository) subscriptionOf(ctx context.Context, userID string) (Subscription, error) {
	var s Subscription
	err := r.db.QueryRow(ctx, `SELECT endpoint, p256dh, auth FROM reminders WHERE user_id = $1`, userID).
		Scan(&s.Endpoint, &s.Keys.P256dh, &s.Keys.Auth)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, ErrNotFound
	}
	return s, err
}

// times lists the distinct clock times anyone wants to be reminded at.
func (r *Repository) times(ctx context.Context) ([]string, error) {
	rows, err := r.db.Query(ctx, `SELECT DISTINCT to_char(remind_at, 'HH24:MI') FROM reminders`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

type due struct {
	userID string
	sub    Subscription
}

// claimDue marks and returns the reminders to send now, skipping users who have
// already checked in today. Marking in the same statement prevents doubles.
func (r *Repository) claimDue(ctx context.Context, today dates.Date, from, to string) ([]due, error) {
	rows, err := r.db.Query(ctx,
		`UPDATE reminders r SET last_sent_on = $1
		  WHERE r.remind_at BETWEEN $2::text::time AND $3::text::time
		    AND (r.last_sent_on IS NULL OR r.last_sent_on < $1)
		    AND NOT EXISTS (SELECT 1 FROM daily_logs l WHERE l.user_id = r.user_id AND l.log_date = $1)
		 RETURNING r.user_id::text, r.endpoint, r.p256dh, r.auth`,
		today.Time(), from, to)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (due, error) {
		var d due
		err := row.Scan(&d.userID, &d.sub.Endpoint, &d.sub.Keys.P256dh, &d.sub.Keys.Auth)
		return d, err
	})
}
