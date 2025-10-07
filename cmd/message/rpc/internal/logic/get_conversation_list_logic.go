package logic

import (
	"context"

	"HallloIM/cmd/message/rpc/internal/model"
	"HallloIM/cmd/message/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_message/message"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetConversationListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetConversationListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConversationListLogic {
	return &GetConversationListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取会话列表
func (l *GetConversationListLogic) GetConversationList(in *message.GetConversationListReq) (*message.GetConversationListResp, error) {
	// 参数验证
	if in.UserId <= 0 {
		return &message.GetConversationListResp{
			Code:    1001,
			Message: "用户ID无效",
		}, nil
	}

	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 || in.PageSize > 50 {
		in.PageSize = 20
	}

	// 计算偏移量
	offset := (in.Page - 1) * in.PageSize

	// 查询会话列表
	var conversations []model.Conversation
	var total int64

	query := l.svcCtx.DB.Model(&model.Conversation{}).Where("user_id = ?", in.UserId)

	// 获取总数
	err := query.Count(&total).Error
	if err != nil {
		l.Logger.Error("查询会话总数失败:", err)
		return &message.GetConversationListResp{
			Code:    1002,
			Message: "获取会话列表失败",
		}, nil
	}

	// 获取分页数据
	err = query.Order("last_message_time DESC").Offset(int(offset)).Limit(int(in.PageSize)).Find(&conversations).Error
	if err != nil {
		l.Logger.Error("查询会话列表失败:", err)
		return &message.GetConversationListResp{
			Code:    1003,
			Message: "获取会话列表失败",
		}, nil
	}

	// 转换会话格式
	var conversationInfos []*message.ConversationInfo
	for _, conv := range conversations {
		conversationInfos = append(conversationInfos, &message.ConversationInfo{
			Id:              conv.ID,
			UserId:          conv.UserID,
			TargetId:        conv.TargetID,
			ChatType:        conv.ChatType,
			LastMessage:     conv.LastMessage,
			LastMessageTime: conv.LastMessageTime.Unix(),
			UnreadCount:     conv.UnreadCount,
			CreatedAt:       conv.CreatedAt.Unix(),
			UpdatedAt:       conv.UpdatedAt.Unix(),
		})
	}

	return &message.GetConversationListResp{
		Code:          0,
		Message:       "获取成功",
		Conversations: conversationInfos,
		Total:         total,
	}, nil
}
