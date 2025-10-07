package message

import (
	"context"

	"HallloIM/cmd/message/api/internal/svc"
	"HallloIM/cmd/message/api/internal/types"
	"HallloIM/cmd/message/rpc/message_client"
	"HallloIM/pkg/middleware"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMessageHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMessageHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMessageHistoryLogic {
	return &GetMessageHistoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMessageHistoryLogic) GetMessageHistory(req *types.GetMessageHistoryReq) (resp *types.GetMessageHistoryResp, err error) {
	// 从JWT context中获取用户ID
	userId, ok := middleware.GetUserIdFromContext(l.ctx)
	if !ok {
		return &types.GetMessageHistoryResp{
			Code:    1001,
			Message: "用户未登录",
		}, nil
	}

	// 根据会话ID确定聊天类型和目标ID
	var chatType int32 = 1                  // 默认单聊
	var targetId int64 = req.ConversationId // 简化处理，实际需要从会话表查询

	// 构建RPC请求
	rpcReq := &message_client.GetMessageHistoryReq{
		UserId:        userId,
		TargetId:      targetId,
		ChatType:      chatType,
		LastMessageId: req.LastMessageId,
		Limit:         req.PageSize,
	}

	// 调用RPC服务
	rpcResp, err := l.svcCtx.MessageRpc.GetMessageHistory(l.ctx, rpcReq)
	if err != nil {
		l.Logger.Error("调用RPC获取消息历史失败:", err)
		return &types.GetMessageHistoryResp{
			Code:    1002,
			Message: "获取消息历史失败",
		}, nil
	}

	if rpcResp.Code != 0 {
		return &types.GetMessageHistoryResp{
			Code:    rpcResp.Code,
			Message: rpcResp.Message,
		}, nil
	}

	// 转换消息列表
	var messages []types.MessageInfo
	for _, msg := range rpcResp.Messages {
		messages = append(messages, types.MessageInfo{
			Id:             msg.Id,
			ConversationId: req.ConversationId,
			SenderId:       msg.SenderId,
			Content:        msg.Content,
			MessageType:    msg.MessageType,
			Status:         msg.Status,
			CreatedAt:      msg.CreatedAt,
		})
	}

	return &types.GetMessageHistoryResp{
		Code:    0,
		Message: "获取成功",
		Data: types.MessageList{
			Messages: messages,
			HasMore:  rpcResp.HasMore,
		},
	}, nil
}
