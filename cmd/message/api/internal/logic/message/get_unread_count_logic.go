package message

import (
	"context"

	"HallloIM/cmd/message/api/internal/svc"
	"HallloIM/cmd/message/api/internal/types"
	"HallloIM/pkg/middleware"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUnreadCountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUnreadCountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUnreadCountLogic {
	return &GetUnreadCountLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUnreadCountLogic) GetUnreadCount() (resp *types.GetUnreadCountResp, err error) {
	// 从JWT context中获取用户ID
	_, ok := middleware.GetUserIdFromContext(l.ctx)
	if !ok {
		return &types.GetUnreadCountResp{
			Code:    1001,
			Message: "用户未登录",
		}, nil
	}

	// 查询用户的总未读消息数
	// 这里需要实现具体的查询逻辑，暂时返回0
	totalUnread := int32(0) // TODO: 实现未读消息统计

	return &types.GetUnreadCountResp{
		Code:    0,
		Message: "获取成功",
		Data: types.UnreadCountData{
			TotalCount: totalUnread,
		},
	}, nil
}
