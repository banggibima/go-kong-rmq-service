package redis_repo

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/banggibima/kong-rmq-service/app/domain/example_domain"
)

const cacheTTL = 10 * time.Minute

type exampleCacheRepo struct {
	rds *redis.Client
}

// NewExampleCacheRepository meng-construct implementasi ExampleCacheRepository.
func NewExampleCacheRepository(rds *redis.Client) example_domain.ExampleCacheRepository {
	return &exampleCacheRepo{rds: rds}
}

func cacheKey(id uint64) string {
	return fmt.Sprintf("example:%d", id)
}

func (r *exampleCacheRepo) Get(ctx context.Context, id uint64) (*example_domain.Example, error) {
	val, err := r.rds.Get(ctx, cacheKey(id)).Result()
	if err == redis.Nil {
		return nil, nil // cache miss, bukan error
	}
	if err != nil {
		return nil, err
	}

	var e example_domain.Example
	if err := json.Unmarshal([]byte(val), &e); err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *exampleCacheRepo) Set(ctx context.Context, e *example_domain.Example) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return r.rds.Set(ctx, cacheKey(e.ID), b, cacheTTL).Err()
}

func (r *exampleCacheRepo) Invalidate(ctx context.Context, id uint64) error {
	return r.rds.Del(ctx, cacheKey(id)).Err()
}
