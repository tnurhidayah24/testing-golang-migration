CREATE TABLE auth.refresh_tokens (
 hash text PRIMARY KEY, session_id text NOT NULL REFERENCES auth.sessions(id) ON DELETE CASCADE, used boolean NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_auth_refresh_tokens_session_id ON auth.refresh_tokens(session_id);
