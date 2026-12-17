-- Kullanıcı check-in oturumları fiziksel sensör oturumlarından ayrıdır.
-- Tek masa / tek kullanıcı için eşzamanlı birden fazla aktif check-in yasaklanır.
CREATE TABLE app_users (
    id BIGSERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE auth_tokens (
    token_hash TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX auth_tokens_user_idx ON auth_tokens(user_id);
CREATE TABLE user_checkins (
    id BIGSERIAL PRIMARY KEY,
    desk_id INTEGER NOT NULL REFERENCES desks(id),
    user_id BIGINT NOT NULL REFERENCES app_users(id),
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    ended_at TIMESTAMPTZ,
    absent_since TIMESTAMPTZ,
    CONSTRAINT user_checkins_duration CHECK (ended_at IS NULL OR ended_at >= started_at)
);
CREATE UNIQUE INDEX one_active_user_per_desk ON user_checkins(desk_id) WHERE ended_at IS NULL;
CREATE UNIQUE INDEX one_active_desk_per_user ON user_checkins(user_id) WHERE ended_at IS NULL;
CREATE INDEX user_checkins_user_history ON user_checkins(user_id, started_at DESC);
