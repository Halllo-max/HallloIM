package model

import "time"

type Message struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement"`
	SenderID    int64     `gorm:"column:sender_id;not null;index"`
	ReceiverID  int64     `gorm:"column:receiver_id;index"` // 私聊时使用
	GroupID     int64     `gorm:"column:group_id;index"`    // 群聊时使用
	MessageType int32     `gorm:"column:message_type;not null;comment:1=文本,2=图片,3=语音,4=视频,5=文件"`
	Content     string    `gorm:"column:content;type:text"`
	Extra       string    `gorm:"column:extra;type:text"` // 额外信息，如文件大小、时长等
	Status      int32     `gorm:"column:status;default:1;comment:1=正常,2=撤回"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Message) TableName() string {
	return "messages_im"
}

type Conversation struct {
	ID              int64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID          int64     `gorm:"column:user_id;not null;index"`
	TargetID        int64     `gorm:"column:target_id;not null;index"` // 对方用户ID或群组ID
	ChatType        int32     `gorm:"column:chat_type;not null;comment:1=私聊,2=群聊"`
	LastMessage     string    `gorm:"column:last_message;size:500"`
	LastMessageTime time.Time `gorm:"column:last_message_time"`
	UnreadCount     int32     `gorm:"column:unread_count;default:0"`
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Conversation) TableName() string {
	return "conversations_im"
}

// RabbitMQ 消息结构
type RabbitMessage struct {
	Action           string `json:"action"`                // 操作类型: send, recall, read
	MessageID        int64  `json:"message_id"`            // 消息ID
	SenderID         int64  `json:"sender_id"`             // 发送者ID
	ReceiverID       int64  `json:"receiver_id,omitempty"` // 接收者ID（私聊）
	GroupID          int64  `json:"group_id,omitempty"`    // 群组ID（群聊）
	ConversationID   int64  `json:"conversation_id"`       // 会话ID
	ConversationType int32  `json:"conversation_type"`     // 会话类型: 1=私聊, 2=群聊
	Content          string `json:"content"`               // 消息内容
	MessageType      int32  `json:"message_type"`          // 消息类型: 1=文本, 2=图片, 3=语音, 4=视频, 5=文件
	Timestamp        int64  `json:"timestamp"`             // 时间戳
	RetryCount       int32  `json:"retry_count"`           // 重试次数
	Extra            string `json:"extra,omitempty"`       // 额外信息
}
