package svc

import (
	"HallloIM/cmd/websocket/internal/config"
	"HallloIM/pkg/database"

	"github.com/go-redis/redis/v8"
)

type ServiceContext struct {
	Config config.Config
	Redis  *redis.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	rdb, err := database.NewRedis(c.RedisCfg)
	if err != nil {
		panic(err)
	}

	return &ServiceContext{
		Config: c,
		Redis:  rdb,
	}
}
