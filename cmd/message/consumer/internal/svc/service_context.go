package svc

import (
	consumerconfig "HallloIM/cmd/message/consumer/internal/config"
	"HallloIM/pkg/database"
	"HallloIM/pkg/proto/pb_message/message"
	"fmt"

	"github.com/go-redis/redis/v8"
	amqp091 "github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config     consumerconfig.Config
	DB         *gorm.DB
	RabbitMQ   *amqp091.Connection
	Redis      *redis.Client
	MessageRpc message.MessageClient
}

func NewServiceContext(c consumerconfig.Config) *ServiceContext {
	db, err := database.NewMySQL(c.MySQLCfg)
	fmt.Printf("Loaded MySQL Config: host=%s, port=%d, user=%s, db=%s\n",
		c.MySQLCfg.Host,
		c.MySQLCfg.Port,
		c.MySQLCfg.Username,
		c.MySQLCfg.Database,
	)

	if err != nil {
		fmt.Printf("MySQL connection failed: %v\n", err)
		panic(err)
	}

	fmt.Println("MySQL connected successfully!")

	rabbitmq, err := database.NewRabbitMQ(c.RabbitMQCfg)
	fmt.Printf("Load RabbitMQ Config: host=%s, port=%d, user=%s, vhost=%s\n",
		c.RabbitMQCfg.Host,
		c.RabbitMQCfg.Port,
		c.RabbitMQCfg.Username,
		c.RabbitMQCfg.Vhost,
	)

	if err != nil {
		fmt.Printf("RabbitMQ connection failed: %v\n", err)
		panic(err)
	}

	fmt.Println("RabbitMQ connected successfully!")

	rdb, err := database.NewRedis(c.RedisCfg)
	fmt.Printf("Loaded Redis Config: host=%s, db=%d\n",
		c.RedisCfg.Addr,
		c.RedisCfg.DB,
	)

	if err != nil {
		fmt.Printf("Redis connection failed: %v\n", err)
		panic(err)
	}

	fmt.Println("Redis connected successfully!")

	return &ServiceContext{
		Config:     c,
		DB:         db,
		RabbitMQ:   rabbitmq,
		Redis:      rdb,
		MessageRpc: nil,
	}
}
