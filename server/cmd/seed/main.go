// Command seed loads a test scenario into one user's diary (development only).
//
//	go run ./cmd/seed -scenario=ovulation -user=latest -reset
//
// -user=latest means the browser that used the app most recently.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/platform/config"
	"lunapulse/server/internal/platform/database"
	"lunapulse/server/internal/platform/dates"
	"lunapulse/server/internal/seed"
)

func main() {
	scenario := flag.String("scenario", "", "one of: "+strings.Join(seed.Names, ", "))
	user := flag.String("user", "", `user id, or "latest" for the most recently used browser (required)`)
	reset := flag.Bool("reset", false, "allow deleting that user's existing data")
	flag.Parse()
	if err := run(*scenario, *user, *reset); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(scenario, user string, reset bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	data, ok := seed.Build(scenario, dates.Of(time.Now().In(cfg.Location)))
	if !ok {
		return fmt.Errorf("unknown scenario %q (use: %s)", scenario, strings.Join(seed.Names, ", "))
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		return err
	}
	userID, err := findUser(ctx, db, user)
	if err != nil {
		return err
	}

	// Seeding replaces real health data, so existing rows need explicit consent.
	var existing int
	if err := db.QueryRow(ctx,
		`SELECT (SELECT count(*) FROM cycles WHERE user_id::text = $1) + (SELECT count(*) FROM daily_logs WHERE user_id::text = $1)`,
		userID).Scan(&existing); err != nil {
		return err
	}
	if existing > 0 && !reset {
		return errors.New("that user already has data; run again with -reset to delete it")
	}

	for _, table := range []string{"health_alerts", "predictions", "daily_logs", "cycles"} {
		if _, err := db.Exec(ctx, "DELETE FROM "+table+" WHERE user_id::text = $1", userID); err != nil {
			return err
		}
	}
	cycles, logs := cycle.NewRepository(db), dailylog.NewRepository(db)
	for _, c := range data.Cycles {
		if err := cycles.Insert(ctx, userID, c.StartDate, c.EndDate); err != nil {
			return err
		}
	}
	for _, l := range data.Logs {
		if err := logs.Upsert(ctx, userID, l); err != nil {
			return err
		}
	}
	fmt.Printf("seeded scenario %q: %d periods, %d check-ins\n", scenario, len(data.Cycles), len(data.Logs))
	return nil
}

func findUser(ctx context.Context, db *pgxpool.Pool, user string) (string, error) {
	query, args := `SELECT id::text FROM users WHERE id::text = $1`, []any{user}
	switch user {
	case "":
		return "", errors.New(`say whose diary to fill: -user=latest or -user=<id>`)
	case "latest":
		query, args = `SELECT user_id::text FROM devices ORDER BY last_seen_at DESC LIMIT 1`, nil
	}
	var id string
	err := db.QueryRow(ctx, query, args...).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errors.New("no such user: open the web app once, then try again")
	}
	return id, err
}
