package auth

import (
	"context"

	"HallloIM/cmd/user/api/internal/svc"
	"HallloIM/cmd/user/api/internal/types"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	// 调用RPC服务进行登录
	rpcReq := &user.LoginReq{
		Username: req.Username,
		Password: req.Password,
	}
	rpcResp, err := l.svcCtx.UserRpc.Login(l.ctx, rpcReq)
	if err != nil {
		l.Logger.Error("调用RPC登录失败:", err)
		return &types.LoginResp{
			Code:    1001,
			Message: "登录失败",
		}, nil
	}

	if rpcResp.Code != 0 {
		return &types.LoginResp{
			Code:    rpcResp.Code,
			Message: rpcResp.Message,
		}, nil
	}

	// 转换RPC响应为API响应格式
	// 注意：API的LoginData包含token和user_info，而RPC的LoginResp直接包含token和data
	apiUserInfo := types.UserInfo{
		Id:       rpcResp.Data.Id,
		Username: rpcResp.Data.Username,
		Email:    rpcResp.Data.Email,
		Nickname: "", // TODO: 从数据库获取
		Avatar:   "", // TODO: 从数据库获取
	}

	apiLoginData := types.LoginData{
		Token:    rpcResp.Token,
		UserInfo: apiUserInfo,
	}

	return &types.LoginResp{
		Code:    0,
		Message: "登录成功",
		Data:    apiLoginData,
	}, nil
}
