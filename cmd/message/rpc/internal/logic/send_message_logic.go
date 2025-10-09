package logic

import (
	"HallloIM/cmd/message/model"
	"HallloIM/cmd/message/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_message/message"
	"HallloIM/pkg/util"
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	NormalExchange   = "message_exchange_HallloIM"
	NormalQueue      = "message_queue_HallloIM"
)

type SendMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSendMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendMessageLogic {
	return &SendMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 发送消息
func (l *SendMessageLogic) SendMessage(in *message.SendMessageReq) (*message.SendMessageResp, error) {
	// 参数验证
	if in.SenderId <= 0 {
		return &message.SendMessageResp{
			Code:    1001,
			Message: "发送者ID无效",
		}, nil
	}

	if in.MessageType < 1 || in.MessageType > 5 {
		return &message.SendMessageResp{
			Code:    1002,
			Message: "消息类型无效",
		}, nil
	}

	// 验证接收者：私聊需要receiver_id，群聊需要group_id
	if in.GroupId == 0 && in.ReceiverId == 0 {
		return &message.SendMessageResp{
			Code:    1003,
			Message: "接收者ID或群组ID必须提供一个",
		}, nil
	}

	if in.GroupId > 0 && in.ReceiverId > 0 {
		return &message.SendMessageResp{
			Code:    1004,
			Message: "不能同时指定接收者和群组",
		}, nil
	}

	// 生成消息ID
	messageId := util.GenerateMessageId()

	// 确定会话类型
	var conversationType int32 = 1 // 默认私聊
	if in.GroupId > 0 {
		conversationType = 2 // 群聊
	}

	// 构造 RabbitMQ 消息
	rabbitMsg := model.RabbitMessage{
		Action:           "send",
		MessageID:        messageId,
		SenderID:         in.SenderId,
		ReceiverID:       in.ReceiverId,
		GroupID:          in.GroupId,
		ConversationID:   0, // 暂时设为0，后续由消费者生成
		ConversationType: conversationType,
		Content:          in.Content,
		MessageType:      in.MessageType,
		Timestamp:        time.Now().Unix(),
		RetryCount:       0,
		Extra:            in.Extra,
	}

	// 序列化消息
	msgBody, err := json.Marshal(rabbitMsg)
	if err != nil {
		l.Logger.Error("序列化消息失败:", err)
		return &message.SendMessageResp{
			Code:    1005,
			Message: "发送消息失败",
		}, nil
	}

	// 发布到 RabbitMQ
	err = l.publishToRabbitMQ("message.send", msgBody)
	if err != nil {
		l.Logger.Error("发布消息到RabbitMQ失败:", err)
		return &message.SendMessageResp{
			Code:    1006,
			Message: "发送消息失败",
		}, nil
	}

	// 返回成功（消息已发布到队列，异步处理）
	return &message.SendMessageResp{
		Code:      0,
		Message:   "发送成功",
		MessageId: messageId,
		Timestamp: time.Now().Unix(),
	}, nil
}

// publishToRabbitMQ 发布消息到RabbitMQ
func (l *SendMessageLogic) publishToRabbitMQ(routingKey string, body []byte) error {
	ch, err := l.svcCtx.RabbitMQ.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	// 启用confirm模式
	if err := ch.Confirm(false); err != nil {
		return err
	}
	// 设置confirm回调
	confirms := ch.NotifyPublish(make(chan amqp091.Confirmation, 1))

	// 线程安全有序的哈希表，用于存放消息的序号以及内容
	messageMap := make(map[uint64]string)
	var mu sync.Mutex

	// 消息确认成功回调（异步处理）
	go func() {
		for confirm := range confirms {
			mu.Lock()
			message, exists := messageMap[confirm.DeliveryTag]
			if exists {
				delete(messageMap, confirm.DeliveryTag)
			}
			mu.Unlock()

			if confirm.Ack {
				l.Logger.Infof("消息 %d 已确认发布", confirm.DeliveryTag)
			} else {
				l.Logger.Errorf("消息 %d 未确认发布: %s", confirm.DeliveryTag, message)
			}
		}
	}()

	// 发布消息
	err = ch.PublishWithContext(
		l.ctx,
		NormalExchange, // exchange
		routingKey,                  // routing key
		false,                       // mandatory
		false,                       // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	if err != nil {
		return err
	}

	// 等待确认
	confirmed := <-confirms
	if !confirmed.Ack {
		return fmt.Errorf("message not confirmed by RabbitMQ")
	}

	// 声明交换机
	err = ch.ExchangeDeclare(
		NormalExchange, // name
		"direct",                    // type
		true,                        // durable
		false,                       // auto-deleted
		false,                       // internal
		false,                       // no-wait
		nil,                         // arguments
	)
	if err != nil {
		return err
	}

	// 声明队列
	q, err := ch.QueueDeclare(
		NormalQueue, // name
		true,                     // durable
		false,                    // delete when unused
		false,                    // exclusive
		false,                    // no-wait
		nil,
	)
	if err != nil {
		return err
	}

	// 绑定队列到交换机
	err = ch.QueueBind(
		q.Name,                      // queue name
		routingKey,                  // routing key
		NormalExchange, // exchange
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// 发布消息
	err = ch.PublishWithContext(
		l.ctx,
		NormalExchange, // exchange
		routingKey,                  // routing key
		false,                       // mandatory
		false,                       // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	if err != nil {
		return err
	}

	// 记录消息序号和内容
	seqNo := ch.GetNextPublishSeqNo()
	mu.Lock()
	messageMap[seqNo] = string(body) // 存储消息内容用于nack时输出
	mu.Unlock()

	return nil
}

// 获取消息预览文本
func getMessagePreview(messageType int32, content string) string {
	switch messageType {
	case 1: // 文本
		if len(content) > 50 {
			return content[:50] + "..."
		}
		return content
	case 2: // 图片
		return "[图片]"
	case 3: // 语音
		return "[语音]"
	case 4: // 视频
		return "[视频]"
	case 5: // 文件
		return "[文件]"
	default:
		return "[未知消息]"
	}
}

// ProcessMessage 处理消息（供consumer调用）
func (l *SendMessageLogic) ProcessMessage(in *message.ProcessMessageReq) (*message.ProcessMessageResp, error) {
	// 存储消息到数据库
	msg := model.Message{
		ID:          in.MessageId,
		SenderID:    in.SenderId,
		ReceiverID:  in.ReceiverId,
		GroupID:     in.GroupId,
		MessageType: in.MessageType,
		Content:     in.Content,
		Extra:       in.Extra,
		Status:      1,
		CreatedAt:   time.Now(),
	}

	if err := l.svcCtx.DB.Create(&msg).Error; err != nil {
		l.Logger.Error("Failed to save message:", err)
		return &message.ProcessMessageResp{
			Code:    1001,
			Message: "保存消息失败",
		}, nil
	}

	// 更新或创建会话
	if err := l.updateConversation(in); err != nil {
		l.Logger.Error("Failed to update conversation:", err)
		// 会话更新失败不影响消息存储
	}

	return &message.ProcessMessageResp{
		Code:    0,
		Message: "处理成功",
	}, nil
}

// updateConversation 更新会话信息
func (l *SendMessageLogic) updateConversation(in *message.ProcessMessageReq) error {
	// 确定会话类型
	var conversationType int32 = 1 // 默认私聊
	if in.GroupId > 0 {
		conversationType = 2 // 群聊
	}

	// 确定会话参与者
	var targetID int64
	var participants []int64

	if in.GroupId > 0 {
		// 群聊
		targetID = in.GroupId
		// 群聊会话targetID就是群ID，参与者需要从群成员获取
		// 这里简化处理，实际需要查询群成员
		participants = []int64{in.SenderId} // 暂时只包含发送者
	} else {
		// 私聊
		targetID = in.ReceiverId
		participants = []int64{in.SenderId, in.ReceiverId}
	}

	// 获取消息预览
	preview := getMessagePreview(in.MessageType, in.Content)

	// 更新会话
	for _, userID := range participants {
		conversation := model.Conversation{
			UserID:          userID,
			TargetID:        targetID,
			ChatType:        conversationType,
			LastMessage:     preview,
			LastMessageTime: time.Now(),
			UnreadCount:     1, // 简化处理
		}

		// 使用 Upsert 逻辑
		if err := l.svcCtx.DB.Where(model.Conversation{
			UserID:   userID,
			TargetID: targetID,
		}).Assign(conversation).FirstOrCreate(&conversation).Error; err != nil {
			return err
		}
	}

	return nil
}
