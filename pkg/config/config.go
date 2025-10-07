// pkg/config/config.go
package config

import (
	"fmt"
	"time"

	// "github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

// 基础共享配置
type BaseConfig struct {
	MySQL         MySQLConfig
	Redis         RedisConfig
	RabbitMQ      RabbitMQConfig
	Elasticsearch ElasticsearchConfig
	Log           LogConfig
}

// // API 服务配置 (用于 HTTP API 服务)
// type APIConfig struct {
// 	rest.RestConf
// 	BaseConfig
// 	JWT JWTConfig

// 	// RPC 客户端配置
// 	UserRpc    zrpc.RpcClientConf
// 	MessageRpc zrpc.RpcClientConf
// 	GroupRpc   zrpc.RpcClientConf
// 	SearchRpc  zrpc.RpcClientConf
// 	IMRpc      zrpc.RpcClientConf
// }

// RPC 服务配置 (用于 gRPC 服务)
type RPCConfig struct {
	zrpc.RpcServerConf
	BaseConfig
}

type Config struct {
	Server        ServerConfig        `yaml:"server"`
	MySQL         MySQLConfig         `yaml:"mysql"`
	Redis         RedisConfig         `yaml:"redis"`
	RabbitMQ      RabbitMQConfig      `yaml:"rabbitmq"`
	Elasticsearch ElasticsearchConfig `yaml:"elasticsearch"`
	JWT           JWTConfig           `yaml:"jwt"`
	Log           LogConfig           `yaml:"log"`
}

type ServerConfig struct {
	Name string `yaml:"name"`
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"` // debug, release
}

type MySQLConfig struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	Username        string        `yaml:"username"`
	Password        string        `yaml:"password"`
	Database        string        `yaml:"database"`
	Charset         string        `yaml:"charset"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

// GetDSN 生成 MySQL 数据源名称
func (m MySQLConfig) GetDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		m.Username, m.Password, m.Host, m.Port, m.Database, m.Charset)
}

type RedisConfig struct {
	Addr         string        `yaml:"addr"`
	Password     string        `yaml:"password"`
	DB           int           `yaml:"db"`
	PoolSize     int           `yaml:"pool_size"`
	MinIdleConns int           `yaml:"min_idle_conns"`
	DialTimeout  time.Duration `yaml:"dial_timeout"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

type RabbitMQConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	Username     string `yaml:"username"`
	Password     string `yaml:"password"`
	Vhost        string `yaml:"vhost"`
	URL          string `yaml:"url"`
	Exchange     string `yaml:"exchange"`
	ExchangeType string `yaml:"exchange_type"`
}

// GetURL 生成 RabbitMQ 连接URL
func (r RabbitMQConfig) GetURL() string {
	if r.URL != "" {
		return r.URL
	}
	url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		r.Username, r.Password, r.Host, r.Port, r.Vhost)
	return url
}

type ElasticsearchConfig struct {
	Addresses []string `yaml:"addresses"`
	Username  string   `yaml:"username"`
	Password  string   `yaml:"password"`
}

type JWTConfig struct {
	AccessSecret string        `yaml:"secret"`
	Expiration   time.Duration `yaml:"expiration"`
}

type LogConfig struct {
	Level      string `yaml:"level"`
	Format     string `yaml:"format"`
	Output     string `yaml:"output"`
	MaxSize    int    `yaml:"max_size"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAge     int    `yaml:"max_age"`
}
