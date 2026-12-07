// Package user holds accounts (one per browser, see package auth).
package user

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Tier        string `json:"tier"`
}

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

func (r *Repository) Get(ctx context.Context, id string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, `SELECT id::text, display_name, tier FROM users WHERE id::text = $1`, id).
		Scan(&u.ID, &u.DisplayName, &u.Tier)
	return u, err
}
