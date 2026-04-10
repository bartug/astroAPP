-- Stellara Database Schema

-- 001: Users
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email           TEXT UNIQUE NOT NULL,
    display_name    TEXT NOT NULL,
    avatar_url      TEXT,
    auth_provider   TEXT NOT NULL CHECK (auth_provider IN ('google', 'apple')),
    provider_id     TEXT NOT NULL,
    locale          TEXT NOT NULL DEFAULT 'en',
    timezone        TEXT NOT NULL DEFAULT 'UTC',
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (auth_provider, provider_id)
);
CREATE INDEX idx_users_provider ON users(auth_provider, provider_id);

-- 002: Birth Charts
CREATE TABLE birth_charts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    birth_date      DATE NOT NULL,
    birth_time      TIME,
    birth_time_known BOOLEAN NOT NULL DEFAULT false,
    latitude        DOUBLE PRECISION NOT NULL,
    longitude       DOUBLE PRECISION NOT NULL,
    place_name      TEXT NOT NULL,
    place_id        TEXT,
    sun_sign        SMALLINT NOT NULL,
    moon_sign       SMALLINT,
    rising_sign     SMALLINT,
    planets_json    JSONB NOT NULL,
    houses_json     JSONB,
    aspects_json    JSONB NOT NULL,
    chart_svg       TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX idx_birth_charts_user ON birth_charts(user_id);

-- 003: Friendships
CREATE TABLE friendships (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    requester_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    addressee_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status          TEXT NOT NULL CHECK (status IN ('pending', 'accepted', 'blocked')),
    compatibility_score SMALLINT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (requester_id, addressee_id),
    CHECK (requester_id <> addressee_id)
);
CREATE INDEX idx_friendships_addressee ON friendships(addressee_id, status);
CREATE INDEX idx_friendships_requester ON friendships(requester_id, status);

-- 004: Compatibility Details
CREATE TABLE compatibility_details (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    friendship_id   UUID NOT NULL REFERENCES friendships(id) ON DELETE CASCADE,
    physical_score  SMALLINT NOT NULL,
    emotional_score SMALLINT NOT NULL,
    mental_score    SMALLINT NOT NULL,
    spiritual_score SMALLINT NOT NULL,
    overall_score   SMALLINT NOT NULL,
    aspects_json    JSONB NOT NULL,
    narrative_json  JSONB,
    radar_data_json JSONB NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX idx_compat_friendship ON compatibility_details(friendship_id);

-- 005: Subscriptions
CREATE TABLE subscriptions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tier                TEXT NOT NULL CHECK (tier IN ('free', 'premium')),
    platform            TEXT NOT NULL CHECK (platform IN ('apple', 'google')),
    store_product_id    TEXT NOT NULL,
    store_transaction_id TEXT UNIQUE,
    purchase_token      TEXT,
    status              TEXT NOT NULL CHECK (status IN ('active', 'expired', 'cancelled', 'grace_period', 'billing_retry')),
    current_period_start TIMESTAMPTZ,
    current_period_end   TIMESTAMPTZ,
    auto_renew          BOOLEAN NOT NULL DEFAULT true,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_subscriptions_user ON subscriptions(user_id, status);
CREATE INDEX idx_subscriptions_store_txn ON subscriptions(store_transaction_id);

-- 006: Daily Horoscopes
CREATE TABLE daily_horoscopes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sign            SMALLINT NOT NULL,
    date            DATE NOT NULL,
    tier            TEXT NOT NULL CHECK (tier IN ('free', 'premium')),
    locale          TEXT NOT NULL DEFAULT 'en',
    content_json    JSONB NOT NULL,
    transit_context JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (sign, date, tier, locale)
);
CREATE INDEX idx_horoscopes_date_sign ON daily_horoscopes(date, sign);

-- 007: Notifications
CREATE TABLE notifications (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type            TEXT NOT NULL CHECK (type IN ('transit_alert', 'social_alert', 'daily_message', 'chaos_mode', 'system')),
    title           TEXT NOT NULL,
    body            TEXT NOT NULL,
    data_json       JSONB,
    is_read         BOOLEAN NOT NULL DEFAULT false,
    is_premium      BOOLEAN NOT NULL DEFAULT false,
    scheduled_at    TIMESTAMPTZ,
    sent_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_notifications_user_unread ON notifications(user_id, is_read) WHERE NOT is_read;
CREATE INDEX idx_notifications_scheduled ON notifications(scheduled_at) WHERE sent_at IS NULL;

-- 008: Push Tokens
CREATE TABLE push_tokens (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    platform        TEXT NOT NULL CHECK (platform IN ('ios', 'android')),
    token           TEXT NOT NULL,
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, token)
);

-- 009: Friend Codes
CREATE TABLE friend_codes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    code            TEXT UNIQUE NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_friend_codes_code ON friend_codes(code) WHERE expires_at > NOW();

-- 010: Notification Preferences
CREATE TABLE notification_preferences (
    user_id             UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    daily_horoscope     BOOLEAN NOT NULL DEFAULT true,
    transit_alerts      BOOLEAN NOT NULL DEFAULT true,
    social_alerts       BOOLEAN NOT NULL DEFAULT true,
    chaos_mode          BOOLEAN NOT NULL DEFAULT false,
    quiet_hours_start   TIME,
    quiet_hours_end     TIME,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 011: Refresh Tokens
CREATE TABLE refresh_tokens (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash      TEXT UNIQUE NOT NULL,
    device_info     TEXT,
    expires_at      TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at      TIMESTAMPTZ
);
CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id) WHERE revoked_at IS NULL;

-- Updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply updated_at triggers
CREATE TRIGGER trg_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_birth_charts_updated_at BEFORE UPDATE ON birth_charts FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_friendships_updated_at BEFORE UPDATE ON friendships FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_subscriptions_updated_at BEFORE UPDATE ON subscriptions FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_push_tokens_updated_at BEFORE UPDATE ON push_tokens FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_notif_prefs_updated_at BEFORE UPDATE ON notification_preferences FOR EACH ROW EXECUTE FUNCTION update_updated_at();
