package logic

import (
	"context"

	"HallloIM/cmd/user/rpc/internal/model"
	"HallloIM/cmd/user/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserListLogic {
	return &GetUserListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取用户列表
func (l *GetUserListLogic) GetUserList(in *user.GetUserListReq) (*user.GetUserListResp, error) {
	// 参数验证和默认值设置
	page := in.Page
	pageSize := in.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20 // 默认每页20条，最大100条
	}

	// 计算偏移量
	offset := (page - 1) * pageSize

	// 查询用户列表
	var users []model.User
	var total int64

	// 查询总数
	err := l.svcCtx.DB.Model(&model.User{}).Where("status = ?", 1).Count(&total).Error
	if err != nil {
		l.Logger.Error("查询用户总数失败:", err)
		return &user.GetUserListResp{
			Code:    1001,
			Message: "查询失败",
		}, nil
	}

	// 查询用户列表
	err = l.svcCtx.DB.Where("status = ?", 1).
		Order("created_at DESC").
		Limit(int(pageSize)).
		Offset(int(offset)).
		Find(&users).Error
	if err != nil {
		l.Logger.Error("查询用户列表失败:", err)
		return &user.GetUserListResp{
			Code:    1002,
			Message: "查询失败",
		}, nil
	}

	// 转换为响应格式
	var userInfoList []*user.UserInfo
	for _, u := range users {
		userInfoList = append(userInfoList, &user.UserInfo{
			Id:        u.ID,
			Username:  u.Username,
			Email:     u.Email,
			Status:    u.Status,
			CreatedAt: u.CreatedAt.Unix(),
			UpdatedAt: u.UpdatedAt.Unix(),
		})
	}

	return &user.GetUserListResp{
		Code:    0,
		Message: "获取成功",
		Users:   userInfoList,
		Total:   total,
	}, nil
}
