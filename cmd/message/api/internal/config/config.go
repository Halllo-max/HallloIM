package config

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Auth struct {
		AccessSecret string
		AccessExpire int64
	}

	// 数据库配置
	MySQL struct {
		DataSource string
	}

	// Redis 配置
	Redis struct {
		Addr string
		Pass string
		DB   int
	}

	// RPC 客户端配置
	UserRpc zrpc.RpcClientConf

	MessageRpc zrpc.RpcClientConf
}
