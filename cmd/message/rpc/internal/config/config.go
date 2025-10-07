package config

import (
	"HallloIM/pkg/config"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	Name     string `yaml:"name"`
    ListenOn string `yaml:"listenOn"`
    Mode     string `yaml:"mode"`
	
	zrpc.RpcServerConf
	MySQLCfg config.MySQLConfig `yaml:"mysql_config"` 
	RedisCfg config.RedisConfig `yaml:"redis_config"`
	RabbitMQCfg config.RabbitMQConfig `yaml:"rabbitmq_config"`
}

