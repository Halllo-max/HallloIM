package user

import (
	"context"

	"HallloIM/pkg/middleware"
	"HallloIM/cmd/user/api/internal/svc"
	"HallloIM/cmd/user/api/internal/types"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFriendListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFriendListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendListLogic {
	return &GetFriendListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFriendListLogic) GetFriendList() (resp *types.GetFriendListResp, err error) {
	// 从JWT context中获取用户ID
	userId, ok := middleware.GetUserIdFromContext(l.ctx)
	if !ok {
		return &types.GetFriendListResp{
			Code:    1001,
			Message: "用户未登录",
		}, nil
	}

	// 调用RPC服务获取好友列表
	rpcReq := &user.GetFriendListReq{
		UserId: userId,
	}
	rpcResp, err := l.svcCtx.UserRpc.GetFriendList(l.ctx, rpcReq)
	if err != nil {
		l.Logger.Error("调用RPC获取好友列表失败:", err)
		return &types.GetFriendListResp{
			Code:    1002,
			Message: "获取好友列表失败",
		}, nil
	}

	if rpcResp.Code != 0 {
		return &types.GetFriendListResp{
			Code:    rpcResp.Code,
			Message: rpcResp.Message,
		}, nil
	}

	// 转换RPC响应为API响应格式
	var friendList []types.UserInfo
	for _, friend := range rpcResp.Friends {
		// 转换好友信息
		apiFriend := types.UserInfo{
			Id:       friend.FriendInfo.Id,
			Username: friend.FriendInfo.Username,
			Email:    friend.FriendInfo.Email,
			Nickname: "", // TODO: 从数据库获取
			Avatar:   "", // TODO: 从数据库获取
		}
		friendList = append(friendList, apiFriend)
	}

	return &types.GetFriendListResp{
		Code:    0,
		Message: "获取成功",
		Data:    friendList,
	}, nil
}
