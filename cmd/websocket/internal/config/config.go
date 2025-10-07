package config

import (
	"HallloIM/pkg/config"
)

type Config struct {
	Name string `yaml:"name"`
	Mode string `yaml:"mode"`
	ListenOn int    `yaml:"listen_on"`

	RedisCfg config.RedisConfig `yaml:"redis_config"`
}
