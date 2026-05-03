package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

func initRedis() error {
	addr := os.Getenv("REDIS_URL")
	if addr == "" {
		host := os.Getenv("REDIS_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("REDIS_PORT")
		if port == "" {
			port = "6379"
		}
		addr = host + ":" + port
	}

	// Handle redis:// URL format
	if strings.HasPrefix(addr, "redis://") {
		u, err := url.Parse(addr)
		if err != nil {
			return fmt.Errorf("parse redis url: %w", err)
		}
		addr = u.Host
	}

	rdb = redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     os.Getenv("REDIS_PASSWORD"),
		DB:           0,
		PoolSize:     10,
		MinIdleConns: 2,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return rdb.Ping(ctx).Err()
}

func closeRedis() {
	if rdb != nil {
		rdb.Close()
	}
}

func pingRedis(ctx context.Context) bool {
	return rdb.Ping(ctx).Err() == nil
}

// getFromCache returns the raw bytes stored at key, or error if missing/expired.
func getFromCache(ctx context.Context, key string) ([]byte, error) {
	val, err := rdb.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	return val, nil
}

// setInCache stores raw bytes with a TTL.
func setInCache(ctx context.Context, key string, value []byte, ttl time.Duration) {
	rdb.Set(ctx, key, value, ttl)
}

// deleteFromCache removes a single key.
func deleteFromCache(ctx context.Context, key string) {
	rdb.Del(ctx, key)
}

// bustCacheByPattern deletes all keys matching a glob pattern.
// Using SCAN to avoid blocking Redis with KEYS in production.
func bustCacheByPattern(ctx context.Context, pattern string) {
	var cursor uint64
	for {
		keys, nextCursor, err := rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			break
		}
		if len(keys) > 0 {
			rdb.Del(ctx, keys...)
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
}

// Cart-specific helpers — stored as JSON blobs, keyed by user ID, TTL 24h
func cartKey(userID string) string {
	return "cart:" + userID
}

func getCart(ctx context.Context, userID string) (*cartType, error) {
	data, err := getFromCache(ctx, cartKey(userID))
	if err != nil {
		return nil, err
	}
	return unmarshalCart(data)
}

func saveCart(ctx context.Context, userID string, cart *cartType) error {
	data, err := marshalCart(cart)
	if err != nil {
		return err
	}
	setInCache(ctx, cartKey(userID), data, 24*time.Hour)
	return nil
}

func deleteCart(ctx context.Context, userID string) error {
	return rdb.Del(ctx, cartKey(userID)).Err()
}

// buildCacheKey produces a stable string from query params (sorted for consistency).
func buildCacheKey(params url.Values) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, params.Get(k)))
	}
	return strings.Join(parts, "&")
}
