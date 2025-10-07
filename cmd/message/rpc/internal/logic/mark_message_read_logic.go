package logic

import (
	"context"

	"HallloIM/cmd/message/rpc/internal/model"
	"HallloIM/cmd/message/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_message/message"

	"github.com/zeromicro/go-zero/core/logx"
)

type MarkMessageReadLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewMarkMessageReadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MarkMessageReadLogic {
	return &MarkMessageReadLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 标记消息已读
func (l *MarkMessageReadLogic) MarkMessageRead(in *message.MarkMessageReadReq) (*message.MarkMessageReadResp, error) {
	// 参数验证
	if in.UserId <= 0 || in.TargetId <= 0 {
		return &message.MarkMessageReadResp{
			Code:    1001,
			Message: "用户ID或目标ID无效",
		}, nil
	}

	if in.ChatType != 1 && in.ChatType != 2 {
		return &message.MarkMessageReadResp{
			Code:    1002,
			Message: "聊天类型无效",
		}, nil
	}

	// 开启事务
	tx := l.svcCtx.DB.Begin()

	// 如果指定了具体消息ID，只标记该消息
	if in.MessageId > 0 {
		var msg model.Message
		err := tx.Where("id = ? AND status = 1", in.MessageId).First(&msg).Error
		if err != nil {
			tx.Rollback()
			l.Logger.Error("查找消息失败:", err)
			return &message.MarkMessageReadResp{
				Code:    1003,
				Message: "消息不存在",
			}, nil
		}

		// 验证用户是否有权限标记这条消息
		if in.ChatType == 1 { // 私聊
			if (msg.SenderID != in.UserId && msg.ReceiverID != in.UserId) ||
				(msg.SenderID != in.TargetId && msg.ReceiverID != in.TargetId) {
				tx.Rollback()
				return &message.MarkMessageReadResp{
					Code:    1004,
					Message: "无权限操作此消息",
				}, nil
			}
		} else { // 群聊
			if msg.GroupID != in.TargetId {
				tx.Rollback()
				return &message.MarkMessageReadResp{
					Code:    1005,
					Message: "消息不属于指定群组",
				}, nil
			}
		}
	} else {
		// 如果没有指定消息ID，标记所有来自目标用户的未读消息
		if in.ChatType == 1 {
			// 私聊：标记来自目标用户的所有消息为已读
			err := tx.Model(&model.Message{}).
				Where("sender_id = ? AND receiver_id = ? AND status = 1", in.TargetId, in.UserId).
				Update("status", 1).Error // 这里可以考虑添加一个read_status字段
			if err != nil {
				tx.Rollback()
				l.Logger.Error("标记私聊消息已读失败:", err)
				return &message.MarkMessageReadResp{
					Code:    1006,
					Message: "标记消息已读失败",
				}, nil
			}
		} else {
			// 群聊：标记群组中所有消息为已读
			err := tx.Model(&model.Message{}).
				Where("group_id = ? AND status = 1", in.TargetId).
				Update("status", 1).Error
			if err != nil {
				tx.Rollback()
				l.Logger.Error("标记群聊消息已读失败:", err)
				return &message.MarkMessageReadResp{
					Code:    1007,
					Message: "标记消息已读失败",
				}, nil
			}
		}
	}

	// 更新会话的未读计数
	err := tx.Model(&model.Conversation{}).
		Where("user_id = ? AND target_id = ? AND chat_type = ?", in.UserId, in.TargetId, in.ChatType).
		Update("unread_count", 0).Error
	if err != nil {
		tx.Rollback()
		l.Logger.Error("更新会话未读计数失败:", err)
		return &message.MarkMessageReadResp{
			Code:    1008,
			Message: "标记消息已读失败",
		}, nil
	}

	// 提交事务
	err = tx.Commit().Error
	if err != nil {
		l.Logger.Error("事务提交失败:", err)
		return &message.MarkMessageReadResp{
			Code:    1009,
			Message: "标记消息已读失败",
		}, nil
	}

	return &message.MarkMessageReadResp{
		Code:    0,
		Message: "标记成功",
	}, nil
}
