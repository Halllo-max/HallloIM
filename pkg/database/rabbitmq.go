// pkg/database/rabbitmq.go
package database

import (
	"HallloIM/pkg/config"

	amqp091 "github.com/rabbitmq/amqp091-go"
)

func NewRabbitMQ(c config.RabbitMQConfig) (*amqp091.Connection, error) {
	conn, err := amqp091.Dial(c.GetURL())
	if err != nil {
		return nil, err
	}
	return conn, nil
}
