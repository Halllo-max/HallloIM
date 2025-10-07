package auth

import (
	"context"

	"HallloIM/cmd/user/api/internal/svc"
	"HallloIM/cmd/user/api/internal/types"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterReq) (resp *types.RegisterResp, err error) {
	// 调用RPC服务进行注册
	rpcReq := &user.RegisterReq{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
		// 注意：API支持nickname，但RPC的RegisterReq没有nickname字段
		// RPC只处理核心注册逻辑，nickname可以后续通过UpdateUserInfo更新
	}
	rpcResp, err := l.svcCtx.UserRpc.Register(l.ctx, rpcReq)
	if err != nil {
		l.Logger.Error("调用RPC注册失败:", err)
		return &types.RegisterResp{
			Code:    1001,
			Message: "注册失败",
		}, nil
	}

	if rpcResp.Code != 0 {
		return &types.RegisterResp{
			Code:    rpcResp.Code,
			Message: rpcResp.Message,
		}, nil
	}

	// 转换RPC响应为API响应格式
	apiUserInfo := types.UserInfo{
		Id:       rpcResp.Data.Id,
		Username: rpcResp.Data.Username,
		Email:    rpcResp.Data.Email,
		Nickname: req.Nickname, // 使用API请求中的nickname
		Avatar:   "",           // 注册时默认空
	}

	return &types.RegisterResp{
		Code:    0,
		Message: "注册成功",
		Data:    apiUserInfo,
	}, nil
}
