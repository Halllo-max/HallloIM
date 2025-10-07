// cmd/user/rpc/internal/svc/service_context.go
package svc

import (
	"HallloIM/cmd/user/rpc/internal/config"
	"HallloIM/pkg/database"
	"time"

	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	Redis  *redis.Client
}

func NewServiceContext(c config.Config) *ServiceContext {

	mysqlConf := c.MySQLCfg
	mysqlConf.Charset = "utf8mb4"
	mysqlConf.MaxIdleConns = 10
	mysqlConf.MaxOpenConns = 100
	mysqlConf.ConnMaxLifetime = 3600 * time.Second

	// 连接 MySQL
	db, err := database.NewMySQL(mysqlConf)
	if err != nil {
		panic(err)
	}

	// 使用配置中的 Redis 配置
	redisConf := c.RedisCfg

	// 连接 Redis
	rdb, err := database.NewRedis(redisConf)
	if err != nil {
		panic(err)
	}

	return &ServiceContext{
		Config: c,
		DB:     db,
		Redis:  rdb,
	}
}
