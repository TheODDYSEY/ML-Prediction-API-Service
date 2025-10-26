package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Cache wraps the Redis client
type Cache struct {
	client *redis.Client
	logger *zap.Logger
	ttl    time.Duration
}

// CachedPrediction represents a cached prediction result
type CachedPrediction struct {
	Value      float64   `json:"value"`
	Confidence float64   `json:"confidence"`
	CachedAt   time.Time `json:"cached_at"`
}

// ConnectRedis establishes a connection to Redis
func ConnectRedis(addr, password string, db int, logger *zap.Logger) (*Cache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.Info("Successfully connected to Redis", zap.String("addr", addr))

	return &Cache{
		client: client,
		logger: logger,
		ttl:    1 * time.Hour, // Default TTL of 1 hour
	}, nil
}

// Close closes the Redis connection
func (c *Cache) Close() error {
	return c.client.Close()
}

// SetTTL sets the default TTL for cached items
func (c *Cache) SetTTL(ttl time.Duration) {
	c.ttl = ttl
}

// GetCachedPrediction retrieves a cached prediction by key
func (c *Cache) GetCachedPrediction(ctx context.Context, key string) (*CachedPrediction, bool, error) {
	val, err := c.client.Get(ctx, c.buildKey(key)).Result()
	if err == redis.Nil {
		// Cache miss
		c.logger.Debug("Cache miss", zap.String("key", key))
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("failed to get cached prediction: %w", err)
	}

	var cached CachedPrediction
	if err := json.Unmarshal([]byte(val), &cached); err != nil {
		return nil, false, fmt.Errorf("failed to unmarshal cached prediction: %w", err)
	}

	c.logger.Debug("Cache hit", zap.String("key", key))
	return &cached, true, nil
}

// SetCachedPrediction stores a prediction in the cache
func (c *Cache) SetCachedPrediction(ctx context.Context, key string, value, confidence float64) error {
	cached := CachedPrediction{
		Value:      value,
		Confidence: confidence,
		CachedAt:   time.Now(),
	}

	data, err := json.Marshal(cached)
	if err != nil {
		return fmt.Errorf("failed to marshal prediction: %w", err)
	}

	if err := c.client.Set(ctx, c.buildKey(key), data, c.ttl).Err(); err != nil {
		return fmt.Errorf("failed to set cached prediction: %w", err)
	}

	c.logger.Debug("Cached prediction",
		zap.String("key", key),
		zap.Float64("value", value),
		zap.Duration("ttl", c.ttl))

	return nil
}

// DeleteCachedPrediction removes a prediction from the cache
func (c *Cache) DeleteCachedPrediction(ctx context.Context, key string) error {
	if err := c.client.Del(ctx, c.buildKey(key)).Err(); err != nil {
		return fmt.Errorf("failed to delete cached prediction: %w", err)
	}

	c.logger.Debug("Deleted cached prediction", zap.String("key", key))
	return nil
}

// GetCacheStats returns cache statistics
func (c *Cache) GetCacheStats(ctx context.Context) (map[string]string, error) {
	info, err := c.client.Info(ctx, "stats").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get cache stats: %w", err)
	}

	dbSize, err := c.client.DBSize(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get db size: %w", err)
	}

	stats := map[string]string{
		"info":    info,
		"db_size": fmt.Sprintf("%d", dbSize),
	}

	return stats, nil
}

// FlushCache clears all cached predictions
func (c *Cache) FlushCache(ctx context.Context) error {
	if err := c.client.FlushDB(ctx).Err(); err != nil {
		return fmt.Errorf("failed to flush cache: %w", err)
	}

	c.logger.Info("Cache flushed successfully")
	return nil
}

// HealthCheck verifies the Redis connection is healthy
func (c *Cache) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("cache health check failed: %w", err)
	}
	return nil
}

// buildKey creates a prefixed cache key
func (c *Cache) buildKey(key string) string {
	return fmt.Sprintf("ml:prediction:%s", key)
}

// IncrementCounter increments a counter in Redis (useful for metrics)
func (c *Cache) IncrementCounter(ctx context.Context, counterName string) error {
	key := fmt.Sprintf("ml:counter:%s", counterName)
	if err := c.client.Incr(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to increment counter: %w", err)
	}
	return nil
}

// GetCounter retrieves a counter value
func (c *Cache) GetCounter(ctx context.Context, counterName string) (int64, error) {
	key := fmt.Sprintf("ml:counter:%s", counterName)
	val, err := c.client.Get(ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get counter: %w", err)
	}
	return val, nil
}

