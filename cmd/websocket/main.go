package main

import (
	"HallloIM/cmd/websocket/internal/config"
	"HallloIM/cmd/websocket/internal/logic"
	"HallloIM/cmd/websocket/internal/svc"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/goccy/go-yaml"
)

var configFile = flag.String("f", "etc/websocket.yaml", "config file")


func main() {
	flag.Parse()

	var c config.Config
	data, err := os.ReadFile(*configFile)
    if err != nil {
        panic(err)
    }
    if err := yaml.Unmarshal(data, &c); err != nil {
        panic(err)
    }

	// 调试配置加载
	fmt.Printf("配置文件路径: %s\n", *configFile)
	fmt.Printf("Name: %s, ListenOn: %s, Mode: %s\n", c.Name, c.ListenOn, c.Mode)
	fmt.Printf("Redis配置: host=%s, db=%d\n", c.RedisCfg.Addr, c.RedisCfg.DB)

	ctx := svc.NewServiceContext(c)
	server := logic.NewWebSocketServer(ctx)

	log.Println("Starting WebSocket server...")
	server.Start()
}
