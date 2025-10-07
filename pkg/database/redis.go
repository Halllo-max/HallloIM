// pkg/database/redis.go
package database

import (
	"HallloIM/pkg/config"
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	gozero_redis "github.com/zeromicro/go-zero/core/stores/redis"
)

// RedisConfigFromGoZero 将 go-zero 的 Redis 配置转换为自定义配置
func RedisConfigFromGoZero(c gozero_redis.RedisConf) config.RedisConfig {
	return config.RedisConfig{
		Addr:         c.Host,
		Password:     c.Pass,
		DB:           0, // 默认使用 DB 0
		PoolSize:     100,
		MinIdleConns: 10,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}
}

func NewRedis(c config.RedisConfig) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         c.Addr,
		Password:     c.Password,
		DB:           c.DB,
		PoolSize:     c.PoolSize,
		MinIdleConns: c.MinIdleConns,
		DialTimeout:  c.DialTimeout,
		ReadTimeout:  c.ReadTimeout,
		WriteTimeout: c.WriteTimeout,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect redis: %w", err)
	}

	return rdb, nil
}
