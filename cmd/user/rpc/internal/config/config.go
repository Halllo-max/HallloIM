package config

import (
	"HallloIM/pkg/config"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	// 基本配置
	Name     string `yaml:"name"`
	ListenOn string `yaml:"listenOn"`
	Mode     string `yaml:"mode"`

	// 嵌入 RPC 服务配置（但不使用自动加载）
	zrpc.RpcServerConf `yaml:",inline"`

	// JWT 配置
	JWT config.JWTConfig `yaml:"jwt"`

	// 数据库配置
	MySQLCfg config.MySQLConfig `yaml:"mysql_config"`

	// Redis 配置
	RedisCfg config.RedisConfig `yaml:"redis_config"`

	// 日志配置
	Log config.LogConfig `yaml:"log"`
}
