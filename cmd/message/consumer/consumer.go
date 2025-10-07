package main

import (
	"HallloIM/cmd/message/consumer/internal/config"
	"HallloIM/cmd/message/consumer/internal/logic"
	"HallloIM/cmd/message/consumer/internal/svc"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/goccy/go-yaml"
)

var configFile = flag.String("f", "../rpc/etc/message.yaml", "config file")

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
	fmt.Printf("Name: %s, Mode: %s\n", c.Name, c.Mode)
	fmt.Printf("Redis配置: host=%s, db=%d\n", c.RedisCfg.Addr, c.RedisCfg.DB)
	fmt.Printf("RabbitMQ配置: host=%s, port=%d, user=%s, vhost=%s\n",
		c.RabbitMQCfg.Host, c.RabbitMQCfg.Port, c.RabbitMQCfg.Username, c.RabbitMQCfg.Vhost)

	ctx := svc.NewServiceContext(c)
	consumer := logic.NewMessageConsumer(ctx)

	log.Println("Starting message consumer...")
	consumer.Start()

	select {} // 阻塞
}
