DROP TRIGGER IF EXISTS trg_notif_prefs_updated_at ON notification_preferences;
DROP TRIGGER IF EXISTS trg_push_tokens_updated_at ON push_tokens;
DROP TRIGGER IF EXISTS trg_subscriptions_updated_at ON subscriptions;
DROP TRIGGER IF EXISTS trg_friendships_updated_at ON friendships;
DROP TRIGGER IF EXISTS trg_birth_charts_updated_at ON birth_charts;
DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at();

DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS notification_preferences;
DROP TABLE IF EXISTS friend_codes;
DROP TABLE IF EXISTS push_tokens;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS daily_horoscopes;
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS compatibility_details;
DROP TABLE IF EXISTS friendships;
DROP TABLE IF EXISTS birth_charts;
DROP TABLE IF EXISTS users;
