package prediction

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"lunapulse/server/internal/platform/dates"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

// Save keeps one snapshot per day (the latest wins).
func (r *Repository) Save(ctx context.Context, userID string, today dates.Date, p Result) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO predictions (user_id, computed_on, predicted_date, confidence_percent, margin_days, method, ovulation_date, fertility_status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 ON CONFLICT (user_id, computed_on) DO UPDATE SET
		   predicted_date = EXCLUDED.predicted_date,
		   confidence_percent = EXCLUDED.confidence_percent,
		   margin_days = EXCLUDED.margin_days,
		   method = EXCLUDED.method,
		   ovulation_date = EXCLUDED.ovulation_date,
		   fertility_status = EXCLUDED.fertility_status`,
		userID, today.Time(), p.PredictedDate.Time(), p.ConfidencePercent, p.MarginDays, p.Method,
		p.OvulationDate.Time(), p.FertilityStatus)
	return err
}
