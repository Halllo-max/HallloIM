package logic

import (
	"context"

	"HallloIM/cmd/user/rpc/internal/model"
	"HallloIM/cmd/user/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddFriendLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddFriendLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddFriendLogic {
	return &AddFriendLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 添加好友
func (l *AddFriendLogic) AddFriend(in *user.AddFriendReq) (*user.AddFriendResp, error) {
	// 参数验证
	if in.UserId <= 0 || in.FriendId <= 0 {
		return &user.AddFriendResp{
			Code:    1001,
			Message: "用户ID无效",
		}, nil
	}

	// 不能添加自己为好友
	if in.UserId == in.FriendId {
		return &user.AddFriendResp{
			Code:    1002,
			Message: "不能添加自己为好友",
		}, nil
	}

	// 检查要添加的用户是否存在
	var friendUser model.User
	err := l.svcCtx.DB.Where("id = ? AND status = ?", in.FriendId, 1).First(&friendUser).Error
	if err != nil {
		l.Logger.Error("查找要添加的用户失败:", err)
		return &user.AddFriendResp{
			Code:    1003,
			Message: "用户不存在",
		}, nil
	}

	// 检查是否已经是好友
	var existingFriend model.Friend
	err = l.svcCtx.DB.Where("user_id = ? AND friend_id = ? AND status = ?", in.UserId, in.FriendId, 1).First(&existingFriend).Error
	if err == nil {
		return &user.AddFriendResp{
			Code:    1004,
			Message: "已经是好友关系",
		}, nil
	}

	// 添加好友关系（双向）
	tx := l.svcCtx.DB.Begin()

	// 用户A添加用户B为好友
	friend1 := model.Friend{
		UserID:   in.UserId,
		FriendID: in.FriendId,
		Remark:   in.Remark,
		Status:   1,
	}
	err = tx.Create(&friend1).Error
	if err != nil {
		tx.Rollback()
		l.Logger.Error("添加好友关系失败:", err)
		return &user.AddFriendResp{
			Code:    1005,
			Message: "添加好友失败",
		}, nil
	}

	// 用户B也添加用户A为好友
	friend2 := model.Friend{
		UserID:   in.FriendId,
		FriendID: in.UserId,
		Remark:   "", // 对方的备注为空
		Status:   1,
	}
	err = tx.Create(&friend2).Error
	if err != nil {
		tx.Rollback()
		l.Logger.Error("添加反向好友关系失败:", err)
		return &user.AddFriendResp{
			Code:    1006,
			Message: "添加好友失败",
		}, nil
	}

	// 提交事务
	err = tx.Commit().Error
	if err != nil {
		l.Logger.Error("事务提交失败:", err)
		return &user.AddFriendResp{
			Code:    1007,
			Message: "添加好友失败",
		}, nil
	}

	return &user.AddFriendResp{
		Code:    0,
		Message: "添加好友成功",
	}, nil
}
