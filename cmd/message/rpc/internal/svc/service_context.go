package svc

import (
	"HallloIM/cmd/message/rpc/internal/config"
	"HallloIM/pkg/database"
	"fmt"

	"github.com/go-redis/redis/v8"
	amqp091 "github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB *gorm.DB
	Redis *redis.Client
	RabbitMQ *amqp091.Connection
}

func NewServiceContext(c config.Config) *ServiceContext {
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

	return &ServiceContext{
		Config: c,
		DB:     db,
		Redis:  rdb,
		RabbitMQ: rabbitmq,
	}
}
