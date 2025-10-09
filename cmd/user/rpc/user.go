package main

import (
	"flag"
	"fmt"
	"io/ioutil"

	"gopkg.in/yaml.v2"

	"HallloIM/cmd/user/rpc/internal/config"
	"HallloIM/cmd/user/rpc/internal/server"
	"HallloIM/cmd/user/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "/app/deploy-config/user.yaml", "the config file")

func main() {
	flag.Parse()

	// 手动解析 YAML 配置
	data, err := ioutil.ReadFile(*configFile)
	if err != nil {
		panic(err)
	}

	var c config.Config
	err = yaml.Unmarshal(data, &c)
	if err != nil {
		panic(err)
	}

	// 手动设置 RPC 服务配置
	c.RpcServerConf.Name = c.Name
	c.RpcServerConf.ListenOn = c.ListenOn
	c.RpcServerConf.Mode = c.Mode

	// 调试配置加载
	fmt.Printf("配置文件路径: %s\n", *configFile)
	fmt.Printf("Name: %s, ListenOn: %s, Mode: %s\n", c.Name, c.ListenOn, c.Mode)
	fmt.Printf("MySQL配置: host=%s, port=%d, user=%s, db=%s\n",
		c.MySQLCfg.Host, c.MySQLCfg.Port, c.MySQLCfg.Username, c.MySQLCfg.Database)
	fmt.Printf("Redis配置: host=%s, db=%d\n", c.RedisCfg.Addr, c.RedisCfg.DB)

	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		user.RegisterUserServer(grpcServer, server.NewUserServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
