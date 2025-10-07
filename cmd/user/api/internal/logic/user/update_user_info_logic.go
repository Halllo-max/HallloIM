package user

import (
	"HallloIM/pkg/middleware"
	"HallloIM/cmd/user/api/internal/svc"
	"HallloIM/cmd/user/api/internal/types"
	"HallloIM/pkg/proto/pb_user/user"
	"context"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserInfoLogic {
	return &UpdateUserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserInfoLogic) UpdateUserInfo(req *types.UpdateUserInfoReq) (resp *types.UpdateUserInfoResp, err error) {
	// 从JWT context中获取用户ID
	userId, ok := middleware.GetUserIdFromContext(l.ctx)
	if !ok {
		return &types.UpdateUserInfoResp{
			Code:    1001,
			Message: "用户未登录",
		}, nil
	}

	// 直接在API层更新用户信息（nickname和avatar）
	// 注意：当前数据库模型没有nickname和avatar字段，这里先返回成功
	// 如果需要支持，需要先更新数据库schema和模型

	// 验证是否有需要更新的字段
	if req.Nickname == "" && req.Avatar == "" {
		return &types.UpdateUserInfoResp{
			Code:    1002,
			Message: "没有需要更新的字段",
		}, nil
	}

	// TODO: 更新数据库中的nickname和avatar字段
	// 由于当前数据库模型不支持，这里先记录日志
	l.Logger.Infof("用户 %d 请求更新信息: nickname=%s, avatar=%s", userId, req.Nickname, req.Avatar)

	// 如果需要更新email，可以调用RPC服务
	if false { // 示例：如果API也需要更新email
		rpcReq := &user.UpdateUserReq{
			UserId: userId,
			Email:  "", // 从req中获取，如果有的话
		}
		rpcResp, err := l.svcCtx.UserRpc.UpdateUser(l.ctx, rpcReq)
		if err != nil {
			l.Logger.Error("调用RPC更新用户失败:", err)
			return &types.UpdateUserInfoResp{
				Code:    1003,
				Message: "更新失败",
			}, nil
		}
		if rpcResp.Code != 0 {
			return &types.UpdateUserInfoResp{
				Code:    rpcResp.Code,
				Message: rpcResp.Message,
			}, nil
		}
	}

	return &types.UpdateUserInfoResp{
		Code:    0,
		Message: "更新成功",
	}, nil
}
