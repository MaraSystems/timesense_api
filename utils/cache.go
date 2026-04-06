package utils

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

func LazyLoad(
	ctx context.Context,
	cache *redis.Client,
	key string,
	dest any,
	loader func() (any, error),
) error {
	val, err := cache.Get(ctx, key).Result()
	if err == nil {
		println(val)
		// cache hit, deserialize into dest
		return json.Unmarshal([]byte(val), dest)
	}
	if err != redis.Nil {
		return err
	}

	// load data from loader
	loaded, err := loader()
	if err != nil {
		return err
	}

	// serialize and cache
	data, err := json.Marshal(loaded)
	if err != nil {
		return err
	}
	cache.Set(ctx, key, data, time.Hour)

	// deserialize loaded into destination
	return json.Unmarshal(data, dest)
}
