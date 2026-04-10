package rediscache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type CacheRepository struct {
	rdb *redis.Client
}

func NewCacheRepository(rdb *redis.Client) *CacheRepository {
	return &CacheRepository{rdb: rdb}
}

func (c *CacheRepository) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal cache value: %w", err)
	}
	return c.rdb.Set(ctx, key, data, ttl).Err()
}

func (c *CacheRepository) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return fmt.Errorf("get cache key %s: %w", key, err)
	}
	return json.Unmarshal(data, dest)
}

func (c *CacheRepository) Del(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, key).Err()
}

func (c *CacheRepository) GetSubscriptionTier(ctx context.Context, userID uuid.UUID) (string, error) {
	key := fmt.Sprintf("sub:status:%s", userID.String())
	tier, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return tier, nil
}

func (c *CacheRepository) SetSubscriptionTier(ctx context.Context, userID uuid.UUID, tier string) error {
	key := fmt.Sprintf("sub:status:%s", userID.String())
	return c.rdb.Set(ctx, key, tier, 1*time.Hour).Err()
}

// Chart cache
func (c *CacheRepository) SetChart(ctx context.Context, userID uuid.UUID, chart interface{}) error {
	key := fmt.Sprintf("chart:user:%s", userID.String())
	return c.Set(ctx, key, chart, 24*time.Hour)
}

func (c *CacheRepository) GetChart(ctx context.Context, userID uuid.UUID, dest interface{}) error {
	key := fmt.Sprintf("chart:user:%s", userID.String())
	return c.Get(ctx, key, dest)
}

func (c *CacheRepository) InvalidateChart(ctx context.Context, userID uuid.UUID) error {
	key := fmt.Sprintf("chart:user:%s", userID.String())
	return c.Del(ctx, key)
}

// Horoscope cache
func (c *CacheRepository) SetHoroscope(ctx context.Context, sign int, date, tier, locale string, content interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("horoscope:daily:%d:%s:%s:%s", sign, date, tier, locale)
	return c.Set(ctx, key, content, ttl)
}

func (c *CacheRepository) GetHoroscope(ctx context.Context, sign int, date, tier, locale string, dest interface{}) error {
	key := fmt.Sprintf("horoscope:daily:%d:%s:%s:%s", sign, date, tier, locale)
	return c.Get(ctx, key, dest)
}

// Compatibility cache
func (c *CacheRepository) SetCompatibility(ctx context.Context, uid1, uid2 uuid.UUID, data interface{}) error {
	key := compatKey(uid1, uid2)
	return c.Set(ctx, key, data, 7*24*time.Hour)
}

func (c *CacheRepository) GetCompatibility(ctx context.Context, uid1, uid2 uuid.UUID, dest interface{}) error {
	key := compatKey(uid1, uid2)
	return c.Get(ctx, key, dest)
}

func compatKey(uid1, uid2 uuid.UUID) string {
	a, b := uid1.String(), uid2.String()
	if a > b {
		a, b = b, a
	}
	return fmt.Sprintf("compat:%s:%s", a, b)
}

// Friend code
func (c *CacheRepository) SetFriendCode(ctx context.Context, code string, userID uuid.UUID, ttl time.Duration) error {
	key := fmt.Sprintf("friendcode:%s", code)
	return c.rdb.Set(ctx, key, userID.String(), ttl).Err()
}

func (c *CacheRepository) GetFriendCode(ctx context.Context, code string) (uuid.UUID, error) {
	key := fmt.Sprintf("friendcode:%s", code)
	val, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.Parse(val)
}

// Transit cache
func (c *CacheRepository) SetTransits(ctx context.Context, userID uuid.UUID, transits interface{}) error {
	key := fmt.Sprintf("transit:current:%s", userID.String())
	return c.Set(ctx, key, transits, 6*time.Hour)
}

func (c *CacheRepository) GetTransits(ctx context.Context, userID uuid.UUID, dest interface{}) error {
	key := fmt.Sprintf("transit:current:%s", userID.String())
	return c.Get(ctx, key, dest)
}

// Mood
func (c *CacheRepository) SetMood(ctx context.Context, userID uuid.UUID, mood interface{}) error {
	key := fmt.Sprintf("mood:%s", userID.String())
	return c.Set(ctx, key, mood, 24*time.Hour)
}

func (c *CacheRepository) GetMood(ctx context.Context, userID uuid.UUID, dest interface{}) error {
	key := fmt.Sprintf("mood:%s", userID.String())
	return c.Get(ctx, key, dest)
}
