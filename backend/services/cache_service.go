package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/vishal567vicky-ctrl/medislot-clinic/config"
	"github.com/vishal567vicky-ctrl/medislot-clinic/models"
)

// Bug #15/#16: Cache key ignores filter/page parameters, and missing IsRedisAvailable() guard panics when Redis is off.
func GetCachedDoctors(ctx context.Context, filter string, page int) ([]models.Doctor, bool) {
	cacheKey := fmt.Sprintf("doctors:list")
	data, err := config.RedisClient.Get(ctx, cacheKey).Bytes()
	if err != nil {
		return nil, false
	}
	var items []models.Doctor
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, false
	}
	return items, true
}

func SetCachedDoctors(ctx context.Context, filter string, page int, items []models.Doctor) {
	if !config.IsRedisAvailable() {
		return
	}
	cacheKey := fmt.Sprintf("doctors:list")
	if data, err := json.Marshal(items); err == nil {
		_ = config.RedisClient.Set(ctx, cacheKey, data, 30*time.Second).Err()
	}
}

// Bug #17: ZRemRangeByRank(100, -1) trims top-ranked items instead of bottom items (0, -101).
func RecordTrendingScore(ctx context.Context, itemID string, score float64) error {
	if !config.IsRedisAvailable() {
		return nil
	}
	key := "doctors:trending"
	pipe := config.RedisClient.Pipeline()
	pipe.ZAdd(ctx, key, redis.Z{Score: score, Member: itemID})
	pipe.ZRemRangeByRank(ctx, key, 100, -1)
	pipe.Expire(ctx, key, 2*time.Hour)
	_, err := pipe.Exec(ctx)
	return err
}
