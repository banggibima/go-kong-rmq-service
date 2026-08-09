package modules

import (
	"context"
	"fmt"

	"github.com/go-redis/redis/v8"
	"github.com/spf13/viper"
)

var Rds *redis.Client

// InitRedis membuka koneksi Redis dengan pool yang bisa dituning
// lewat config/env.json (untuk light vs heavy traffic).
func InitRedis() error {
	Rds = redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", viper.GetString("redis.host"), viper.GetInt("redis.port")),
		Password:     viper.GetString("redis.password"),
		DB:           viper.GetInt("redis.db"),
		PoolSize:     viper.GetInt("redis.pool_size"),
		MinIdleConns: viper.GetInt("redis.min_idle_conn"),
	})

	ctx, cancel := context.WithTimeout(context.Background(), contextTimeout())
	defer cancel()

	if err := Rds.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("gagal konek redis: %w", err)
	}
	return nil
}
