CREATE TABLE IF NOT EXISTS guest_sessions (
    id TEXT PRIMARY KEY,
    verifier TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    expires_at BIGINT NOT NULL
);
CREATE INDEX IF NOT EXISTS guest_sessions_expiry ON guest_sessions (expires_at);
