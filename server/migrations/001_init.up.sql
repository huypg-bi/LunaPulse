CREATE TABLE users (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email        text UNIQUE,
    display_name text NOT NULL,
    tier         text NOT NULL DEFAULT 'free' CHECK (tier IN ('free', 'vip_beta')),
    created_at   timestamptz NOT NULL DEFAULT now()
);

-- One row per menstrual period. Cycle length is derived from consecutive start dates.
CREATE TABLE cycles (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    start_date date NOT NULL,
    end_date   date,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, start_date),
    CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE TABLE daily_logs (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    log_date          date NOT NULL,
    lifestyle         text[] NOT NULL DEFAULT '{}',
    flow              text NOT NULL DEFAULT '' CHECK (flow IN ('', 'none', 'light', 'medium', 'heavy', 'very_heavy')),
    ovulation_signals text[] NOT NULL DEFAULT '{}',
    body_state        text NOT NULL DEFAULT '' CHECK (body_state IN ('', 'great', 'mild_pain', 'moderate_pain', 'severe_pain', 'fatigue')),
    note              text NOT NULL DEFAULT '',
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, log_date)
);

-- Daily snapshot of what the statistical engine told the user.
CREATE TABLE predictions (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    computed_on        date NOT NULL,
    predicted_date     date NOT NULL,
    confidence_percent int NOT NULL CHECK (confidence_percent BETWEEN 0 AND 100),
    margin_days        int NOT NULL,
    method             text NOT NULL,
    ovulation_date     date NOT NULL,
    fertility_status   text NOT NULL,
    created_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, computed_on)
);

CREATE TABLE health_alerts (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    rule_code       text NOT NULL,
    fingerprint     text NOT NULL,
    is_red_flag     boolean NOT NULL DEFAULT true,
    title           text NOT NULL,
    message         text NOT NULL,
    triggered_on    date NOT NULL,
    acknowledged_at timestamptz,
    resolved_at     timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, fingerprint)
);

-- Default account for the single-user VIP Beta phase.
INSERT INTO users (id, display_name, tier)
VALUES ('00000000-0000-0000-0000-000000000001', 'Bạn', 'vip_beta')
ON CONFLICT (id) DO NOTHING;
