package logic

import (
	"context"

	"HallloIM/cmd/user/rpc/internal/model"
	"HallloIM/cmd/user/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFriendListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetFriendListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendListLogic {
	return &GetFriendListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取好友列表
func (l *GetFriendListLogic) GetFriendList(in *user.GetFriendListReq) (*user.GetFriendListResp, error) {
	// 参数验证
	if in.UserId <= 0 {
		return &user.GetFriendListResp{
			Code:    1001,
			Message: "用户ID无效",
		}, nil
	}

	// 查询好友关系
	var friendRelations []model.Friend
	err := l.svcCtx.DB.Where("user_id = ? AND status = ?", in.UserId, 1).Find(&friendRelations).Error
	if err != nil {
		l.Logger.Error("查询好友关系失败:", err)
		return &user.GetFriendListResp{
			Code:    1002,
			Message: "查询失败",
		}, nil
	}

	// 获取好友详细信息
	var friendInfoList []*user.FriendInfo
	for _, fr := range friendRelations {
		// 查询好友用户信息
		var friendUser model.User
		err := l.svcCtx.DB.Where("id = ? AND status = ?", fr.FriendID, 1).First(&friendUser).Error
		if err != nil {
			l.Logger.Error("查询好友用户信息失败:", err)
			continue // 跳过这个好友，继续处理其他好友
		}

		friendInfoList = append(friendInfoList, &user.FriendInfo{
			Id:       fr.ID,
			UserId:   fr.UserID,
			FriendId: fr.FriendID,
			Remark:   fr.Remark,
			Status:   fr.Status,
			FriendInfo: &user.UserInfo{
				Id:        friendUser.ID,
				Username:  friendUser.Username,
				Email:     friendUser.Email,
				Status:    friendUser.Status,
				CreatedAt: friendUser.CreatedAt.Unix(),
				UpdatedAt: friendUser.UpdatedAt.Unix(),
			},
		})
	}

	return &user.GetFriendListResp{
		Code:    0,
		Message: "获取成功",
		Friends: friendInfoList,
	}, nil
}

