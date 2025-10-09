package logic

import (
	"HallloIM/cmd/message/consumer/internal/svc"
	"HallloIM/cmd/message/model"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	NormalExchange   = "message_exchange_HallloIM"
	NormalQueue      = "message_queue_HallloIM"
	NormalRoutingKey = "message.send"
	DeadExchange     = "message_dead_exchange_HallloIM"
	DeadQueue        = "message_dead_queue_HallloIM"
	DeadRoutingKey   = "message.dead"
	RetryExchange    = "message_retry_exchange_HallloIM"
	RetryQueue       = "message_retry_queue_HallloIM"
	RetryRoutingKey  = "message.retry"
	BackupExchange   = "message_backup_exchange_HallloIM"
	BackupQueue      = "message_backup_queue_HallloIM"
	BackupRoutingKey = "message.backup"
)

type MessageConsumer struct {
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewMessageConsumer(svcCtx *svc.ServiceContext) *MessageConsumer {
	return &MessageConsumer{
		svcCtx: svcCtx,
		Logger: logx.WithContext(context.Background()),
	}
}

func (c *MessageConsumer) Start() {
	// 连接RabbitMQ
	ch, err := c.svcCtx.RabbitMQ.Channel()
	if err != nil {
		c.Logger.Error("Failed to open channel:", err)
		return
	}
	defer ch.Close()

	// 设置Prefetch Count
	err = ch.Qos(
		100,       // prefetch count
		0, // prefetch size
		false,     // global
	)
	if err != nil {
		c.Logger.Error("Failed to set QoS:", err)
		return
	}

	// 声明普通交换机
	err = ch.ExchangeDeclare(
		NormalExchange, // name
		"direct",       // type
		true,           // durable
		false,          // auto-deleted
		false,          // internal
		false,          // no-wait
		amqp091.Table{
			"alternate-exchange": BackupExchange, // 备份交换机
		}, // arguments
	)
	if err != nil {
		c.Logger.Error("Failed to declare normal exchange:", err)
		return
	}

	// 声明死信交换机
	err = ch.ExchangeDeclare(
		DeadExchange, // name
		"direct",     // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {
		c.Logger.Error("Failed to declare dead letter exchange:", err)
		return
	}

	// 声明备份交换机
	err = ch.ExchangeDeclare(
		BackupExchange, // name
		"direct",       // type
		true,           // durable
		false,          // auto-deleted
		false,          // internal
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		c.Logger.Error("Failed to declare backup exchange:", err)
		return
	}

	// 声明普通队列
	nq, err := ch.QueueDeclare(
		NormalQueue, // name
		true,        // durable
		false,       // delete when unused
		false,       // exclusive
		false,       // no-wait
		amqp091.Table{
			"x-message-ttl":             5000,            // 消息TTL为5秒
			"x-dead-letter-exchange":    RetryExchange,   // 死信指向Retry Exchange
			"x-dead-letter-routing-key": RetryRoutingKey, // 路由键
			"x-max-length":              10,              // 正常队列长度为10
		}, // arguments
	)
	if err != nil {
		c.Logger.Error("Failed to declare queue:", err)
		return
	}

	// 绑定普通队列到普通交换机
	err = ch.QueueBind(
		nq.Name,          // queue name
		NormalRoutingKey, // routing key
		NormalExchange,   // exchange
		false,
		nil,
	)
	if err != nil {
		c.Logger.Error("Failed to bind queue:", err)
		return
	}

	// 声明死信队列
	_, err = ch.QueueDeclare(
		DeadQueue, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		c.Logger.Error("Failed to declare dead letter queue:", err)
		return
	}

	// 绑定死信队列到死信交换机
	err = ch.QueueBind(
		DeadQueue,      // queue name
		DeadRoutingKey, // routing key
		DeadExchange,   // exchange
		false,
		nil,
	)
	if err != nil {
		c.Logger.Error("Failed to bind dead letter queue:", err)
		return
	}

	// 声明重试队列（TTL 10秒，死信指向Normal Exchange）
	_, err = ch.QueueDeclare(
		RetryQueue, // name
		true,       // durable
		false,      // delete when unused
		false,      // exclusive
		false,      // no-wait
		amqp091.Table{
			"x-message-ttl":             10000,            // 10秒TTL
			"x-dead-letter-exchange":    NormalExchange,   // 死信指向Normal Exchange
			"x-dead-letter-routing-key": NormalRoutingKey, // 路由键
		}, // arguments
	)
	if err != nil {
		c.Logger.Error("Failed to declare retry queue:", err)
		return
	}

	// 绑定重试队列到重试交换机
	err = ch.QueueBind(
		RetryQueue,      // queue name
		RetryRoutingKey, // routing key
		RetryExchange,   // exchange
		false,
		nil,
	)
	if err != nil {
		c.Logger.Error("Failed to bind retry queue:", err)
		return
	}

	// 消费消息
	msgs, err := ch.Consume(
		nq.Name, // queue
		"",      // consumer
		false,   // auto-ack
		false,   // exclusive
		false,   // no-local
		false,   // no-wait
		nil,     // args
	)
	if err != nil {
		c.Logger.Error("Failed to register consumer:", err)
		return
	}

	// 消费备份队列
	backupMsgs, err := ch.Consume(
		BackupQueue, // queue
		"",          // consumer
		false,       // auto-ack
		false,       // exclusive
		false,       // no-local
		false,       // no-wait
		nil,         // args
	)
	if err != nil {
		c.Logger.Error("Failed to consume backup queue:", err)
		return
	}

	log.Println("Message consumer started, waiting for messages...")

	// 启动goroutine监听备份队列
	go func() {
		for d := range backupMsgs {
			c.processBackupMessage(d)
		}
	}()

	// 监听普通队列
	for d := range msgs {
		c.processMessage(d)
	}
}

func (c *MessageConsumer) processMessage(d amqp091.Delivery) {
	var msg map[string]interface{}
	if err := json.Unmarshal(d.Body, &msg); err != nil {
		c.Logger.Error("Failed to unmarshal message:", err)
		d.Nack(false, false)
		return
	}

	action, ok := msg["action"].(string)
	if !ok {
		c.Logger.Error("Invalid message format: missing action")
		d.Nack(false, false)
		return
	}

	c.Logger.Infof("Processing message: action=%s", action)

	switch action {
	case "send":
		c.processSendMessage(msg, d)
	default:
		c.Logger.Error("Unknown action:", action)
		d.Nack(false, false)
	}
}

func (c *MessageConsumer) processSendMessage(msg map[string]interface{}, d amqp091.Delivery) {
	// 提取消息数据
	messageId, _ := msg["message_id"].(float64)
	senderId, _ := msg["sender_id"].(float64)
	receiverId, _ := msg["receiver_id"].(float64)
	groupId, _ := msg["group_id"].(float64)
	messageType, _ := msg["message_type"].(float64)
	content, _ := msg["content"].(string)
	extra, _ := msg["extra"].(string)
	timestamp, _ := msg["timestamp"].(float64)
	retryCount, _ := msg["retry_count"].(float64)

	// 创建消息记录
	message := model.Message{
		ID:          int64(messageId),
		SenderID:    int64(senderId),
		ReceiverID:  int64(receiverId),
		GroupID:     int64(groupId),
		MessageType: int32(messageType),
		Content:     content,
		Extra:       extra,
		Status:      1,
		CreatedAt:   time.Unix(int64(timestamp), 0),
	}

	// 插入数据库
	err := c.svcCtx.DB.Create(&message).Error
	if err != nil {
		c.Logger.Error("Failed to save message to database:", err)
		d.Nack(false, true) // 重新入队重试
		return
	}

	c.Logger.Infof("Message saved to database: id=%d, sender=%d, receiver=%d", messageId, senderId, receiverId)

	// 推送给在线用户
	pubsherr := c.pushToOnlineUsers(msg)
	if pubsherr != nil {
		c.Logger.Error("Failed to push message to online users:", pubsherr)
		retryCount++
		msg["retry_count"] = retryCount
		if int(retryCount) <= 3 {
			c.publishToRetry(msg) // 发布到Retry Queue，延迟重试
		} else {
			c.publishToBackup(msg) // 多次失败，交给备用交换机
		}
		d.Ack(false) // 确认消费
		return
	}

	// 确认消息处理完成
	d.Ack(false)
	c.Logger.Infof("Message %d processed successfully", int64(messageId))
}

func (c *MessageConsumer) pushToOnlineUsers(msg map[string]interface{}) error {
	// 构造推送消息
	pushMsg := map[string]interface{}{
		"type":         "new_message",
		"message_id":   msg["message_id"],
		"sender_id":    msg["sender_id"],
		"receiver_id":  msg["receiver_id"],
		"group_id":     msg["group_id"],
		"content":      msg["content"],
		"message_type": msg["message_type"],
		"timestamp":    msg["timestamp"],
	}

	// 获取接收者ID
	receiverId, ok := msg["receiver_id"].(float64)
	if !ok {
		c.Logger.Error("Invalid receiver_id in message")
		return fmt.Errorf("invalid receiver_id in message")
	}

	// 构造WebSocket推送格式
	wsMsg := map[string]interface{}{
		"user_id": int64(receiverId),
		"message": pushMsg,
	}

	// 序列化WebSocket消息
	wsMsgBody, err := json.Marshal(wsMsg)
	if err != nil {
		c.Logger.Error("Failed to marshal websocket message:", err)
		return err
	}

	// 发布到Redis
	err = c.svcCtx.Redis.Publish(c.svcCtx.Redis.Context(), "websocket:push", wsMsgBody).Err()
	if err != nil {
		c.Logger.Error("Failed to publish message to Redis:", err)
		return err
	}

	messageId, _ := msg["message_id"].(float64)
	c.Logger.Infof("Message %d pushed to user %d", int64(messageId), int64(receiverId))
	return nil
}

// 发布到死信队列
func (c *MessageConsumer) publishToDead(msg map[string]interface{}) {
	ch, err := c.svcCtx.RabbitMQ.Channel()
	if err != nil {
		c.Logger.Error("Failed to open channel for dead publish:", err)
		return
	}
	defer ch.Close()

	body, _ := json.Marshal(msg)
	err = ch.PublishWithContext(
		context.Background(),
		DeadExchange,   // exchange
		DeadRoutingKey, // routing key
		false,          // mandatory
		false,          // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	if err != nil {
		c.Logger.Error("Failed to publish to dead queue:", err)
	}
}

// 发布到重试队列
func (c *MessageConsumer) publishToRetry(msg map[string]interface{}) {
	ch, err := c.svcCtx.RabbitMQ.Channel()
	if err != nil {
		c.Logger.Error("Failed to open channel for retry publish:", err)
		return
	}
	defer ch.Close()

	body, _ := json.Marshal(msg)
	err = ch.PublishWithContext(
		context.Background(),
		RetryExchange,   // exchange
		RetryRoutingKey, // routing key
		false,           // mandatory
		false,           // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	if err != nil {
		c.Logger.Error("Failed to publish to retry queue:", err)
	}
}

// 发布到备用交换机
func (c *MessageConsumer) publishToBackup(msg map[string]interface{}) {
	ch, err := c.svcCtx.RabbitMQ.Channel()
	if err != nil {
		c.Logger.Error("Failed to open channel for backup publish:", err)
		return
	}
	defer ch.Close()

	body, _ := json.Marshal(msg)
	err = ch.PublishWithContext(
		context.Background(),
		BackupExchange,   // exchange
		BackupRoutingKey, // routing key
		false,            // mandatory
		false,            // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	if err != nil {
		c.Logger.Error("Failed to publish to backup queue:", err)
	}
}

func (c *MessageConsumer) processBackupMessage(d amqp091.Delivery) {
	var msg map[string]interface{}
	if err := json.Unmarshal(d.Body, &msg); err != nil {
		c.Logger.Error("Failed to unmarshal backup message:", err)
		d.Nack(false, false)
		return
	}

	c.Logger.Infof("Processing backup message (failed after retries): %v", msg)

	// 这里可以添加特殊处理逻辑，例如记录到数据库或发送通知
	// 暂时直接确认消费，避免无限重试
	d.Ack(false)
}
