package logic

import (
	"HallloIM/cmd/message/consumer/internal/svc"
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/zeromicro/go-zero/core/logx"
)

type Message struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	SenderID    int64     `gorm:"column:sender_id;not null;index"`
	ReceiverID  int64     `gorm:"column:receiver_id;index"` // 私聊时使用
	GroupID     int64     `gorm:"column:group_id;index"`    // 群聊时使用
	MessageType int32     `gorm:"column:message_type;not null"`
	Content     string    `gorm:"column:content;type:text"`
	Extra       string    `gorm:"column:extra;type:text"`
	Status      int32     `gorm:"column:status;default:1"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Message) TableName() string {
	return "messages_im"
}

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
	ch, err := c.svcCtx.RabbitMQ.Channel()
	if err != nil {
		c.Logger.Error("Failed to open channel:", err)
		return
	}
	defer ch.Close()

	// 声明交换机
	err = ch.ExchangeDeclare(
		"message_exchange", // name
		"direct",           // type
		true,               // durable
		false,              // auto-deleted
		false,              // internal
		false,              // no-wait
		nil,                // arguments
	)
	if err != nil {
		c.Logger.Error("Failed to declare exchange:", err)
		return
	}

	// 声明队列
	q, err := ch.QueueDeclare(
		"message_queue", // name
		true,            // durable
		false,           // delete when unused
		false,           // exclusive
		false,           // no-wait
		nil,             // arguments
	)
	if err != nil {
		c.Logger.Error("Failed to declare queue:", err)
		return
	}

	// 绑定队列到交换机
	err = ch.QueueBind(
		q.Name,             // queue name
		"message.send",     // routing key
		"message_exchange", // exchange
		false,
		nil,
	)
	if err != nil {
		c.Logger.Error("Failed to bind queue:", err)
		return
	}

	// 消费消息
	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		false,  // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		c.Logger.Error("Failed to register consumer:", err)
		return
	}

	log.Println("Message consumer started, waiting for messages...")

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

	// 创建消息记录
	message := Message{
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
		d.Nack(false, false) // 重新入队
		return
	}

	c.Logger.Infof("Message saved to database: id=%d, sender=%d, receiver=%d", messageId, senderId, receiverId)

	// 推送给在线用户
	c.pushToOnlineUsers(msg)

	// 确认消息处理完成
	d.Ack(false)

	c.Logger.Infof("Message %d processed successfully", int64(messageId))
}

func (c *MessageConsumer) pushToOnlineUsers(msg map[string]interface{}) {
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
		return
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
		return
	}

	// 发布到Redis
	err = c.svcCtx.Redis.Publish(c.svcCtx.Redis.Context(), "websocket:push", wsMsgBody).Err()
	if err != nil {
		c.Logger.Error("Failed to publish message to Redis:", err)
		return
	}

	messageId, _ := msg["message_id"].(float64)
	c.Logger.Infof("Message %d pushed to user %d", int64(messageId), int64(receiverId))
}
