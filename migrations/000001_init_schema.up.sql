CREATE TABLE IF NOT EXISTS users (
    id                BIGSERIAL PRIMARY KEY,
    first_name        TEXT NOT NULL,
    last_name         TEXT NOT NULL,
    email             TEXT NOT NULL UNIQUE,
    passwd            TEXT NOT NULL,
    house_number      TEXT NOT NULL DEFAULT '',
    email_verified_at TIMESTAMPTZ,
    is_active         BOOLEAN NOT NULL DEFAULT FALSE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS email_verification_tokens (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_verification_tokens_user ON email_verification_tokens (user_id);

CREATE TABLE IF NOT EXISTS trash (
    id       BIGSERIAL PRIMARY KEY,
    type     TEXT NOT NULL UNIQUE,
    label_hu TEXT NOT NULL
);

INSERT INTO trash (type, label_hu) VALUES
    ('leftover', 'Vegyes'),
    ('recycle',  'Szelektív'),
    ('bio',      'Zöld')
ON CONFLICT (type) DO NOTHING;

CREATE TABLE IF NOT EXISTS user_trash_subscription (
    id       BIGSERIAL PRIMARY KEY,
    user_id  BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    trash_id BIGINT NOT NULL REFERENCES trash(id) ON DELETE RESTRICT,
    UNIQUE (user_id, trash_id)
);

CREATE TABLE IF NOT EXISTS pickup_schedules (
    pickup_date DATE NOT NULL,
    trash_id    BIGINT NOT NULL REFERENCES trash(id) ON DELETE RESTRICT,
    synced_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (pickup_date, trash_id)
);

CREATE INDEX IF NOT EXISTS idx_pickup_schedules_date ON pickup_schedules (pickup_date);

CREATE TABLE IF NOT EXISTS notification_logs (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    pickup_date DATE NOT NULL,
    trash_id    BIGINT NOT NULL REFERENCES trash(id) ON DELETE RESTRICT,
    sent_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, pickup_date, trash_id)
);