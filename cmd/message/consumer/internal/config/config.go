package config

import (
	"github.com/zeromicro/go-zero/zrpc"
	"HallloIM/pkg/config"
)

type Config struct {
	Name     string `yaml:"name"`
	Mode     string `yaml:"mode"`
	// RPC 服务配置（用于连接 Message RPC）
    zrpc.RpcServerConf `yaml:",inline"`

    // 数据库配置
    MySQLCfg config.MySQLConfig `yaml:"mysql_config"`

    // Redis 配置
    RedisCfg config.RedisConfig `yaml:"redis_config"`

    // RabbitMQ 配置
    RabbitMQCfg config.RabbitMQConfig `yaml:"rabbitmq_config"`

    // Message RPC 客户端配置
    MessageRpc zrpc.RpcClientConf `yaml:"message_rpc"`
}
