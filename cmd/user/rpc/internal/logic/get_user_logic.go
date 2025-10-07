package logic

import (
	"context"

	"HallloIM/cmd/user/rpc/internal/model"
	"HallloIM/cmd/user/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取用户信息
func (l *GetUserLogic) GetUser(in *user.GetUserReq) (*user.GetUserResp, error) {
	// 参数验证
	if in.UserId <= 0 {
		return &user.GetUserResp{
			Code:    1001,
			Message: "用户ID无效",
		}, nil
	}

	// 查找用户
	var existingUser model.User
	err := l.svcCtx.DB.Where("id = ?", in.UserId).First(&existingUser).Error
	if err != nil {
		l.Logger.Error("查找用户失败:", err)
		return &user.GetUserResp{
			Code:    1002,
			Message: "用户不存在",
		}, nil
	}

	// 返回用户信息
	return &user.GetUserResp{
		Code:    0,
		Message: "获取成功",
		Data: &user.UserInfo{
			Id:        existingUser.ID,
			Username:  existingUser.Username,
			Email:     existingUser.Email,
			Status:    existingUser.Status,
			CreatedAt: existingUser.CreatedAt.Unix(),
			UpdatedAt: existingUser.UpdatedAt.Unix(),
		},
	}, nil
}
