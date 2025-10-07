package user

import (
	"context"

	"HallloIM/pkg/middleware"
	"HallloIM/cmd/user/api/internal/svc"
	"HallloIM/cmd/user/api/internal/types"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserInfoLogic) GetUserInfo() (resp *types.GetUserInfoResp, err error) {
	// 从JWT context中获取用户ID
	userId, ok := middleware.GetUserIdFromContext(l.ctx)
	if !ok {
		return &types.GetUserInfoResp{
			Code:    1001,
			Message: "用户未登录",
		}, nil
	}

	// 调用RPC服务获取用户信息
	rpcReq := &user.GetUserReq{
		UserId: userId,
	}
	rpcResp, err := l.svcCtx.UserRpc.GetUser(l.ctx, rpcReq)
	if err != nil {
		l.Logger.Error("调用RPC获取用户信息失败:", err)
		return &types.GetUserInfoResp{
			Code:    1002,
			Message: "获取用户信息失败",
		}, nil
	}

	if rpcResp.Code != 0 {
		return &types.GetUserInfoResp{
			Code:    rpcResp.Code,
			Message: rpcResp.Message,
		}, nil
	}

	// 转换RPC响应为API响应格式
	// 注意：API的UserInfo包含nickname和avatar，但RPC的UserInfo没有
	// 这里暂时设置为空字符串
	apiUserInfo := types.UserInfo{
		Id:       rpcResp.Data.Id,
		Username: rpcResp.Data.Username,
		Email:    rpcResp.Data.Email,
		Nickname: "", // TODO: 从数据库或其他服务获取
		Avatar:   "", // TODO: 从数据库或其他服务获取
	}

	return &types.GetUserInfoResp{
		Code:    0,
		Message: "获取成功",
		Data:    apiUserInfo,
	}, nil
}
