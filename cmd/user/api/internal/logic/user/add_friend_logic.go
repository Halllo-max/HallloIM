package user

import (
	"context"

	"HallloIM/cmd/user/api/internal/svc"
	"HallloIM/cmd/user/api/internal/types"
	"HallloIM/pkg/proto/pb_user/user"
	"HallloIM/pkg/middleware"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddFriendLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddFriendLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddFriendLogic {
	return &AddFriendLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddFriendLogic) AddFriend(req *types.AddFriendReq) (resp *types.AddFriendResp, err error) {
	// 从JWT context中获取用户ID
	userId, ok := middleware.GetUserIdFromContext(l.ctx)
	if !ok {
		return &types.AddFriendResp{
			Code:    1001,
			Message: "用户未登录",
		}, nil
	}

	// 验证请求参数
	if req.UserId <= 0 {
		return &types.AddFriendResp{
			Code:    1002,
			Message: "好友ID无效",
		}, nil
	}

	// 不能添加自己为好友
	if req.UserId == userId {
		return &types.AddFriendResp{
			Code:    1003,
			Message: "不能添加自己为好友",
		}, nil
	}

	// 调用RPC服务添加好友
	rpcReq := &user.AddFriendReq{
		UserId:   userId,
		FriendId: req.UserId,
		Remark:   "", // API层可以扩展支持备注
	}
	rpcResp, err := l.svcCtx.UserRpc.AddFriend(l.ctx, rpcReq)
	if err != nil {
		l.Logger.Error("调用RPC添加好友失败:", err)
		return &types.AddFriendResp{
			Code:    1004,
			Message: "添加好友失败",
		}, nil
	}

	return &types.AddFriendResp{
		Code:    rpcResp.Code,
		Message: rpcResp.Message,
	}, nil
}
