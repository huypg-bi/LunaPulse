DROP TABLE devices;

ALTER TABLE users
    DROP COLUMN pin_salt,
    DROP COLUMN pin_hash;

CREATE TABLE auth_sessions (
    token_hash bytea PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    pin_proof  bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
