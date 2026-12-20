CREATE SCHEMA IF NOT EXISTS auth;
CREATE TABLE auth.users (
 id bigserial PRIMARY KEY, email text NOT NULL, salt bytea NOT NULL,
 password_hash bytea NOT NULL, role text NOT NULL DEFAULT 'user'
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_auth_users_email ON auth.users(email);
