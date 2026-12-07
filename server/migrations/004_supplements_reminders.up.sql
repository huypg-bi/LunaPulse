-- Only adds columns and a table: existing check-ins keep all their data and
-- simply read as "nothing taken".
ALTER TABLE daily_logs
    ADD COLUMN supplement_taken boolean NOT NULL DEFAULT false,
    ADD COLUMN supplements      text[]  NOT NULL DEFAULT '{}'
        CHECK (supplements <@ ARRAY['iron_vitamin', 'cycle_regulator', 'pain_relief']);

-- Web Push reminder of one browser (every browser is its own user).
CREATE TABLE reminders (
    user_id      uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    endpoint     text NOT NULL UNIQUE,
    p256dh       text NOT NULL,
    auth         text NOT NULL,
    remind_at    time NOT NULL DEFAULT '21:00', -- wall clock in APP_TIMEZONE
    last_sent_on date,
    created_at   timestamptz NOT NULL DEFAULT now()
);
