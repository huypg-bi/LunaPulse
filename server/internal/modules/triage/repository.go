package triage

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lunapulse/server/internal/platform/dates"
)

// AnyRedFlag reports whether a list contains more than mere notices.
func AnyRedFlag(alerts []Alert) bool {
	for _, a := range alerts {
		if a.IsRedFlag {
			return true
		}
	}
	return false
}

// ErrNotFound means the alert does not exist for this user.
var ErrNotFound = errors.New("alert not found")

type Alert struct {
	ID           string     `json:"id"`
	RuleCode     string     `json:"rule_code"`
	IsRedFlag    bool       `json:"is_red_flag"`
	Title        string     `json:"title"`
	Message      string     `json:"message"`
	TriggeredOn  dates.Date `json:"triggered_on"`
	Acknowledged bool       `json:"acknowledged"`
}

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

// Sync stores the current findings, resolves the ones that no longer apply and
// returns the active alerts.
func (r *Repository) Sync(ctx context.Context, userID string, findings []Finding) ([]Alert, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	keep := []string{}
	for _, f := range findings {
		keep = append(keep, f.Fingerprint)
		// An alert that comes back after being resolved must be acknowledged again.
		_, err := tx.Exec(ctx,
			`INSERT INTO health_alerts (user_id, rule_code, fingerprint, title, message, triggered_on, is_red_flag)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 ON CONFLICT (user_id, fingerprint) DO UPDATE SET
			   is_red_flag = EXCLUDED.is_red_flag,
			   title = EXCLUDED.title,
			   message = EXCLUDED.message,
			   acknowledged_at = CASE WHEN health_alerts.resolved_at IS NULL THEN health_alerts.acknowledged_at END,
			   resolved_at = NULL`,
			userID, f.RuleCode, f.Fingerprint, f.Title, f.Message, f.TriggeredOn.Time(), !f.Notice)
		if err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx,
		`UPDATE health_alerts SET resolved_at = now()
		  WHERE user_id = $1 AND resolved_at IS NULL AND NOT (fingerprint = ANY($2))`,
		userID, keep); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx,
		`SELECT id::text, rule_code, is_red_flag, title, message, triggered_on, acknowledged_at IS NOT NULL
		   FROM health_alerts WHERE user_id = $1 AND resolved_at IS NULL
		  ORDER BY is_red_flag DESC, triggered_on DESC, rule_code`, userID)
	if err != nil {
		return nil, err
	}
	alerts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Alert, error) {
		var a Alert
		var on time.Time
		err := row.Scan(&a.ID, &a.RuleCode, &a.IsRedFlag, &a.Title, &a.Message, &on, &a.Acknowledged)
		a.TriggeredOn = dates.Of(on)
		return a, err
	})
	if err != nil {
		return nil, err
	}
	if alerts == nil {
		alerts = []Alert{}
	}
	return alerts, tx.Commit(ctx)
}

func (r *Repository) Acknowledge(ctx context.Context, userID, id string) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE health_alerts SET acknowledged_at = now() WHERE user_id = $1 AND id::text = $2`, userID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
