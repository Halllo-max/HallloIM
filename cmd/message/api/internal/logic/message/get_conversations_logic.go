package message

import (
	"context"

	"HallloIM/cmd/message/api/internal/svc"
	"HallloIM/cmd/message/api/internal/types"
	"HallloIM/cmd/message/rpc/message_client"
	"HallloIM/pkg/middleware"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetConversationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetConversationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConversationsLogic {
	return &GetConversationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetConversationsLogic) GetConversations() (resp *types.GetConversationsResp, err error) {
	// 从JWT context中获取用户ID
	userId, ok := middleware.GetUserIdFromContext(l.ctx)
	if !ok {
		return &types.GetConversationsResp{
			Code:    1001,
			Message: "用户未登录",
		}, nil
	}

	// 构建RPC请求
	rpcReq := &message_client.GetConversationListReq{
		UserId:   userId,
		Page:     1,  // API层暂时不支持分页
		PageSize: 50, // 获取所有会话
	}

	// 调用RPC服务
	rpcResp, err := l.svcCtx.MessageRpc.GetConversationList(l.ctx, rpcReq)
	if err != nil {
		l.Logger.Error("调用RPC获取会话列表失败:", err)
		return &types.GetConversationsResp{
			Code:    1002,
			Message: "获取会话列表失败",
		}, nil
	}

	if rpcResp.Code != 0 {
		return &types.GetConversationsResp{
			Code:    rpcResp.Code,
			Message: rpcResp.Message,
		}, nil
	}

	// 转换会话列表
	var conversations []types.ConversationInfo
	for _, conv := range rpcResp.Conversations {
		conversations = append(conversations, types.ConversationInfo{
			Id:     conv.Id,
			Type:   conv.ChatType,
			Name:   "", // 需要从用户或群组表获取
			Avatar: "", // 需要从用户或群组表获取
			LastMessage: types.MessageInfo{
				Content:   conv.LastMessage,
				CreatedAt: conv.LastMessageTime,
			},
			UnreadCount: conv.UnreadCount,
			UpdatedAt:   conv.UpdatedAt,
		})
	}

	return &types.GetConversationsResp{
		Code:    0,
		Message: "获取成功",
		Data:    conversations,
	}, nil
}
