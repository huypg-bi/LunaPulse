-- One row per unlocked device. Only hashes are stored, never the token or PIN.
CREATE TABLE auth_sessions (
    token_hash bytea PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    pin_proof  bytea NOT NULL, -- HMAC(token, PIN): changing the PIN ends the session
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
