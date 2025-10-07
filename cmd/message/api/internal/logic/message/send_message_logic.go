package message

import (
	"context"

	"HallloIM/cmd/message/api/internal/svc"
	"HallloIM/cmd/message/api/internal/types"
	"HallloIM/cmd/message/rpc/message_client"
	"HallloIM/pkg/middleware"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendMessageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendMessageLogic {
	return &SendMessageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SendMessageLogic) SendMessage(req *types.SendMessageReq) (resp *types.SendMessageResp, err error) {
	// 从JWT context中获取用户ID
	userId, ok := middleware.GetUserIdFromContext(l.ctx)
	if !ok {
		return &types.SendMessageResp{
			Code:    1001,
			Message: "用户未登录",
		}, nil
	}

	// 根据会话ID获取目标信息（这里需要实现）
	// 为了简化，我们假设会话ID就是目标用户ID或群组ID
	var receiverId, groupId int64
	if req.ConversationType == 1 { // 单聊
		receiverId = req.ConversationId
	} else { // 群聊
		groupId = req.ConversationId
	}

	// 构建RPC请求
	rpcReq := &message_client.SendMessageReq{
		SenderId:    userId,
		ReceiverId:  receiverId,
		GroupId:     groupId,
		MessageType: req.MessageType,
		Content:     req.Content,
		Extra:       "", // API层暂时不支持额外信息
	}

	// 调用RPC服务
	rpcResp, err := l.svcCtx.MessageRpc.SendMessage(l.ctx, rpcReq)
	if err != nil {
		l.Logger.Error("调用RPC发送消息失败:", err)
		return &types.SendMessageResp{
			Code:    1002,
			Message: "发送消息失败",
		}, nil
	}

	if rpcResp.Code != 0 {
		return &types.SendMessageResp{
			Code:    rpcResp.Code,
			Message: rpcResp.Message,
		}, nil
	}

	// 转换响应格式
	return &types.SendMessageResp{
		Code:    0,
		Message: "发送成功",
		Data: types.MessageInfo{
			Id:             rpcResp.MessageId,
			ConversationId: req.ConversationId,
			SenderId:       userId,
			Content:        req.Content,
			MessageType:    req.MessageType,
			Status:         1,
			CreatedAt:      rpcResp.Timestamp,
		},
	}, nil
}
