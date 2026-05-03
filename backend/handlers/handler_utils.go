package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"fluxstore/types"
)

var rdb *redis.Client

// Redis initialization (called from main)
func InitRedis(redisClient *redis.Client) {
	rdb = redisClient
}

// Response helpers
func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respond(w, status, types.APIResponse{Success: false, Error: msg})
}

// JSON parsing
func decodeJSON(r *http.Request, dst interface{}) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// Cache helpers
func pingRedis(ctx context.Context) bool {
	if rdb == nil {
		return false
	}
	return rdb.Ping(ctx).Err() == nil
}

func getFromCache(ctx context.Context, key string) ([]byte, error) {
	val, err := rdb.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	return val, nil
}

func setInCache(ctx context.Context, key string, value []byte, ttl time.Duration) {
	if rdb != nil {
		rdb.Set(ctx, key, value, ttl)
	}
}

func bustCacheByPattern(ctx context.Context, pattern string) {
	if rdb == nil {
		return
	}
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

func buildCacheKey(params url.Values) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params.Get(k))
	}
	return strings.Join(parts, "&")
}

// Cart helpers
func cartKey(userID string) string {
	return "cart:" + userID
}

func getCart(ctx context.Context, userID string) (*types.Cart, error) {
	data, err := getFromCache(ctx, cartKey(userID))
	if err != nil {
		return nil, err
	}
	var cart types.Cart
	err = json.Unmarshal(data, &cart)
	return &cart, err
}

func saveCart(ctx context.Context, userID string, cart *types.Cart) error {
	data, err := json.Marshal(cart)
	if err != nil {
		return err
	}
	setInCache(ctx, cartKey(userID), data, 24*time.Hour)
	return nil
}

func deleteCart(ctx context.Context, userID string) error {
	if rdb == nil {
		return nil
	}
	return rdb.Del(ctx, cartKey(userID)).Err()
}

// Context helpers
func claimsFromCtx(ctx context.Context) *types.Claims {
	claims, _ := ctx.Value("claims").(*types.Claims)
	return claims
}

// Log helper
func logError(msg string, err error) {
	slog.Error(msg, "err", err)
}
