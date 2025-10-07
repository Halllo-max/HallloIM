package logic

import (
	"context"
	"time"

	"HallloIM/cmd/message/rpc/internal/model"
	"HallloIM/cmd/message/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_message/message"

	"github.com/zeromicro/go-zero/core/logx"
)

type RecallMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRecallMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecallMessageLogic {
	return &RecallMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 撤回消息
func (l *RecallMessageLogic) RecallMessage(in *message.RecallMessageReq) (*message.RecallMessageResp, error) {
	// 参数验证
	if in.UserId <= 0 || in.MessageId <= 0 {
		return &message.RecallMessageResp{
			Code:    1001,
			Message: "用户ID或消息ID无效",
		}, nil
	}

	// 查找消息
	var msg model.Message
	err := l.svcCtx.DB.Where("id = ? AND status = 1", in.MessageId).First(&msg).Error
	if err != nil {
		l.Logger.Error("查找消息失败:", err)
		return &message.RecallMessageResp{
			Code:    1002,
			Message: "消息不存在",
		}, nil
	}

	// 验证用户是否有权限撤回这条消息（只能撤回自己发送的消息）
	if msg.SenderID != in.UserId {
		return &message.RecallMessageResp{
			Code:    1003,
			Message: "无权限撤回此消息",
		}, nil
	}

	// 检查消息是否在可撤回的时间范围内（例如2分钟内）
	if time.Since(msg.CreatedAt) > 2*time.Minute {
		return &message.RecallMessageResp{
			Code:    1004,
			Message: "消息已超过撤回时间限制",
		}, nil
	}

	// 开启事务
	tx := l.svcCtx.DB.Begin()

	// 将消息状态标记为撤回
	err = tx.Model(&msg).Update("status", 2).Error // 2表示撤回
	if err != nil {
		tx.Rollback()
		l.Logger.Error("撤回消息失败:", err)
		return &message.RecallMessageResp{
			Code:    1005,
			Message: "撤回消息失败",
		}, nil
	}

	// 更新相关会话的最后一条消息
	// 如果撤回的是最后一条消息，需要更新会话的last_message
	var chatType int32 = 1 // 默认私聊
	var targetID int64 = msg.ReceiverID
	if msg.GroupID > 0 {
		chatType = 2 // 群聊
		targetID = msg.GroupID
	}

	// 查找这条消息是否是会话的最后一条消息
	var lastMessage model.Message
	query := l.svcCtx.DB.Model(&model.Message{}).Where("status = 1")
	if chatType == 1 {
		query = query.Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)",
			msg.SenderID, msg.ReceiverID, msg.ReceiverID, msg.SenderID)
	} else {
		query = query.Where("group_id = ?", msg.GroupID)
	}

	err = query.Order("created_at DESC").First(&lastMessage).Error
	if err == nil {
		// 如果还有其他消息，更新会话的最后一条消息
		err = tx.Model(&model.Conversation{}).
			Where("user_id = ? AND target_id = ? AND chat_type = ?", msg.SenderID, targetID, chatType).
			Updates(map[string]interface{}{
				"last_message":      getMessagePreview(lastMessage.MessageType, lastMessage.Content),
				"last_message_time": lastMessage.CreatedAt,
				"updated_at":        time.Now(),
			}).Error
		if err != nil {
			tx.Rollback()
			l.Logger.Error("更新发送者会话失败:", err)
			return &message.RecallMessageResp{
				Code:    1006,
				Message: "撤回消息失败",
			}, nil
		}

		// 如果是私聊，还要更新接收者的会话
		if chatType == 1 {
			err = tx.Model(&model.Conversation{}).
				Where("user_id = ? AND target_id = ? AND chat_type = ?", msg.ReceiverID, msg.SenderID, 1).
				Updates(map[string]interface{}{
					"last_message":      getMessagePreview(lastMessage.MessageType, lastMessage.Content),
					"last_message_time": lastMessage.CreatedAt,
					"updated_at":        time.Now(),
				}).Error
			if err != nil {
				tx.Rollback()
				l.Logger.Error("更新接收者会话失败:", err)
				return &message.RecallMessageResp{
					Code:    1007,
					Message: "撤回消息失败",
				}, nil
			}
		}
	} else {
		// 如果没有其他消息了，清空会话的最后一条消息
		err = tx.Model(&model.Conversation{}).
			Where("user_id = ? AND target_id = ? AND chat_type = ?", msg.SenderID, targetID, chatType).
			Updates(map[string]interface{}{
				"last_message":      "",
				"last_message_time": time.Now(),
				"updated_at":        time.Now(),
			}).Error
		if err != nil {
			tx.Rollback()
			l.Logger.Error("清空发送者会话失败:", err)
			return &message.RecallMessageResp{
				Code:    1008,
				Message: "撤回消息失败",
			}, nil
		}

		if chatType == 1 {
			err = tx.Model(&model.Conversation{}).
				Where("user_id = ? AND target_id = ? AND chat_type = ?", msg.ReceiverID, msg.SenderID, 1).
				Updates(map[string]interface{}{
					"last_message":      "",
					"last_message_time": time.Now(),
					"updated_at":        time.Now(),
				}).Error
			if err != nil {
				tx.Rollback()
				l.Logger.Error("清空接收者会话失败:", err)
				return &message.RecallMessageResp{
					Code:    1009,
					Message: "撤回消息失败",
				}, nil
			}
		}
	}

	// 提交事务
	err = tx.Commit().Error
	if err != nil {
		l.Logger.Error("事务提交失败:", err)
		return &message.RecallMessageResp{
			Code:    1010,
			Message: "撤回消息失败",
		}, nil
	}

	return &message.RecallMessageResp{
		Code:    0,
		Message: "撤回成功",
	}, nil
}
