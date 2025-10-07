package message

import (
	"context"

	"HallloIM/cmd/message/api/internal/svc"
	"HallloIM/cmd/message/api/internal/types"
	"HallloIM/cmd/message/rpc/message_client"
	"HallloIM/pkg/middleware"

	"github.com/zeromicro/go-zero/core/logx"
)

type MarkMessageReadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMarkMessageReadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MarkMessageReadLogic {
	return &MarkMessageReadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MarkMessageReadLogic) MarkMessageRead(req *types.MarkMessageReadReq) (resp *types.MarkMessageReadResp, err error) {
	// 从JWT context中获取用户ID
	userId, ok := middleware.GetUserIdFromContext(l.ctx)
	if !ok {
		return &types.MarkMessageReadResp{
			Code:    1001,
			Message: "用户未登录",
		}, nil
	}

	// 根据会话ID确定聊天类型和目标ID
	var chatType int32 = 1                  // 默认单聊
	var targetId int64 = req.ConversationId // 简化处理

	// 构建RPC请求
	rpcReq := &message_client.MarkMessageReadReq{
		UserId:    userId,
		TargetId:  targetId,
		ChatType:  chatType,
		MessageId: req.MessageId,
	}

	// 调用RPC服务
	rpcResp, err := l.svcCtx.MessageRpc.MarkMessageRead(l.ctx, rpcReq)
	if err != nil {
		l.Logger.Error("调用RPC标记消息已读失败:", err)
		return &types.MarkMessageReadResp{
			Code:    1002,
			Message: "标记消息已读失败",
		}, nil
	}

	return &types.MarkMessageReadResp{
		Code:    rpcResp.Code,
		Message: rpcResp.Message,
	}, nil
}
