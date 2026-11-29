package cache

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const scanBatchSize = 256

type redisCacheService struct {
	ctx context.Context
	rdb *redis.Client
}

func NewRedisCacheService(
	rdb *redis.Client,
) RedisCacheService {
	return &redisCacheService{
		ctx: context.Background(),
		rdb: rdb,
	}
}

func (cs *redisCacheService) Get(
	key string,
	dest any,
) error {
	data, err := cs.rdb.Get(cs.ctx, key).Bytes()
	if err != nil {
		return err
	}

	return json.Unmarshal(data, dest)
}

func (cs *redisCacheService) Set(
	key string,
	value any,
	ttl time.Duration,
) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return cs.rdb.Set(
		cs.ctx,
		key,
		data,
		ttl,
	).Err()
}

func (cs *redisCacheService) Clear(
	pattern string,
) error {
	// Delete an exact key without scanning Redis.
	if !strings.ContainsAny(pattern, "*?[\\") {
		return cs.rdb.Del(cs.ctx, pattern).Err()
	}

	var cursor uint64

	for {
		keys, nextCursor, err := cs.rdb.Scan(
			cs.ctx,
			cursor,
			pattern,
			scanBatchSize,
		).Result()

		if err != nil {
			return err
		}

		if len(keys) > 0 {
			if err := cs.rdb.Del(
				cs.ctx,
				keys...,
			).Err(); err != nil {
				return err
			}
		}

		cursor = nextCursor

		if cursor == 0 {
			return nil
		}
	}
}

func (cs *redisCacheService) Exists(
	key string,
) (bool, error) {
	count, err := cs.rdb.Exists(
		cs.ctx,
		key,
	).Result()

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
