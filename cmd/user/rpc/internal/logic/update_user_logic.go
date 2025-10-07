package logic

import (
	"context"

	"HallloIM/cmd/user/rpc/internal/model"
	"HallloIM/cmd/user/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 更新用户信息
func (l *UpdateUserLogic) UpdateUser(in *user.UpdateUserReq) (*user.UpdateUserResp, error) {
	// 检查用户是否存在
	var existingUser model.User
	err := l.svcCtx.DB.Where("id = ?", in.UserId).First(&existingUser).Error
	if err != nil {
		l.Logger.Error("查找用户失败:", err)
		return &user.UpdateUserResp{
			Code:    1001,
			Message: "用户不存在",
		}, nil
	}

	// 更新用户信息
	updates := make(map[string]interface{})
	if in.Email != "" {
		updates["email"] = in.Email
	}

	if len(updates) > 0 {
		err = l.svcCtx.DB.Model(&existingUser).Updates(updates).Error
		if err != nil {
			l.Logger.Error("更新用户信息失败:", err)
			return &user.UpdateUserResp{
				Code:    1002,
				Message: "更新失败",
			}, nil
		}
	}

	return &user.UpdateUserResp{
		Code:    0,
		Message: "更新成功",
	}, nil
}
