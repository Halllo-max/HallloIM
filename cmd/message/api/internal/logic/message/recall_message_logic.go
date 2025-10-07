package message

import (
	"context"

	"HallloIM/cmd/message/api/internal/svc"
	"HallloIM/cmd/message/api/internal/types"
	"HallloIM/cmd/message/rpc/message_client"
	"HallloIM/pkg/middleware"

	"github.com/zeromicro/go-zero/core/logx"
)

type RecallMessageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRecallMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecallMessageLogic {
	return &RecallMessageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RecallMessageLogic) RecallMessage(req *types.RecallMessageReq) (resp *types.RecallMessageResp, err error) {
	// 从JWT context中获取用户ID
	userId, ok := middleware.GetUserIdFromContext(l.ctx)
	if !ok {
		return &types.RecallMessageResp{
			Code:    1001,
			Message: "用户未登录",
		}, nil
	}

	// 构建RPC请求
	rpcReq := &message_client.RecallMessageReq{
		UserId:    userId,
		MessageId: req.MessageId,
	}

	// 调用RPC服务
	rpcResp, err := l.svcCtx.MessageRpc.RecallMessage(l.ctx, rpcReq)
	if err != nil {
		l.Logger.Error("调用RPC撤回消息失败:", err)
		return &types.RecallMessageResp{
			Code:    1002,
			Message: "撤回消息失败",
		}, nil
	}

	return &types.RecallMessageResp{
		Code:    rpcResp.Code,
		Message: rpcResp.Message,
	}, nil
}
