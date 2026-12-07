package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

func (r *Repository) create(ctx context.Context, tokenHash []byte) error {
	// Drop visitors who never saved anything and have not come back, so that
	// passers-by do not pile up in the database.
	_, err := r.db.Exec(ctx, `
		DELETE FROM users u
		WHERE u.pin_hash IS NULL
		  AND u.created_at < now() - interval '7 days'
		  AND NOT EXISTS (SELECT 1 FROM devices d WHERE d.user_id = u.id AND d.last_seen_at > now() - interval '7 days')
		  AND NOT EXISTS (SELECT 1 FROM cycles c WHERE c.user_id = u.id)
		  AND NOT EXISTS (SELECT 1 FROM daily_logs l WHERE l.user_id = u.id)
		  AND NOT EXISTS (SELECT 1 FROM reminders m WHERE m.user_id = u.id)`)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, `
		WITH new_user AS (INSERT INTO users (display_name, tier) VALUES ('Bạn', 'vip_beta') RETURNING id)
		INSERT INTO devices (token_hash, user_id) SELECT $1, id FROM new_user`, tokenHash)
	return err
}

func (r *Repository) find(ctx context.Context, tokenHash []byte) (device, error) {
	var d device
	var unlockedUntil *time.Time
	err := r.db.QueryRow(ctx, `
		UPDATE devices d SET last_seen_at = now()
		FROM users u
		WHERE d.token_hash = $1 AND u.id = d.user_id
		RETURNING d.user_id::text, d.unlocked_until, u.pin_salt, u.pin_hash`, tokenHash).
		Scan(&d.userID, &unlockedUntil, &d.pinSalt, &d.pinHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrNoSession
	}
	if unlockedUntil != nil {
		d.unlockedUntil = *unlockedUntil
	}
	return d, err
}

func (r *Repository) setPIN(ctx context.Context, userID string, salt, hash []byte) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE users SET pin_salt = $2, pin_hash = $3 WHERE id::text = $1 AND pin_hash IS NULL`, userID, salt, hash)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrPINExists
	}
	return err
}

func (r *Repository) setUnlockedUntil(ctx context.Context, tokenHash []byte, until time.Time) error {
	var value *time.Time
	if !until.IsZero() {
		value = &until
	}
	_, err := r.db.Exec(ctx, `UPDATE devices SET unlocked_until = $2 WHERE token_hash = $1`, tokenHash, value)
	return err
}

// deleteUser removes everything the user owns (every table cascades).
func (r *Repository) deleteUser(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM users WHERE id::text = $1`, userID)
	return err
}
