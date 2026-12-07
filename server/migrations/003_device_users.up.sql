-- Every browser is its own user; the PIN is optional and chosen in the app.
ALTER TABLE users
    ADD COLUMN pin_salt bytea,
    ADD COLUMN pin_hash bytea;

DROP TABLE auth_sessions;

CREATE TABLE devices (
    token_hash     bytea PRIMARY KEY,
    user_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    unlocked_until timestamptz,
    last_seen_at   timestamptz NOT NULL DEFAULT now(),
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX devices_user_id ON devices (user_id);
