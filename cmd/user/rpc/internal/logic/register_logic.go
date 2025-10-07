package logic

import (
	"context"
	"crypto/md5"
	"fmt"
	"regexp"

	"HallloIM/cmd/user/rpc/internal/model"
	"HallloIM/cmd/user/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 用户注册
func (l *RegisterLogic) Register(in *user.RegisterReq) (*user.RegisterResp, error) {

	// 1. 参数验证
	if len(in.Username) < 3 || len(in.Username) > 20 {
		return &user.RegisterResp{
			Code:    1001,
			Message: "用户名长度必须在3-20个字符之间",
		}, nil
	}

	if len(in.Password) < 6 {
		return &user.RegisterResp{
			Code:    1002,
			Message: "密码长度至少6个字符",
		}, nil
	}

	// 邮箱格式验证
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(in.Email) {
		return &user.RegisterResp{
			Code:    1003,
			Message: "邮箱格式不正确",
		}, nil
	}

	// 2. 检查用户名是否已存在
	var existUser model.User
	err := l.svcCtx.DB.Where("username = ?", in.Username).First(&existUser).Error
	if err == nil {
		return &user.RegisterResp{
			Code:    1004,
			Message: "用户名已存在",
		}, nil
	} else if err != gorm.ErrRecordNotFound {
		l.Logger.Error("检查用户名失败:", err)
		return &user.RegisterResp{
			Code:    1005,
			Message: "系统错误",
		}, nil
	}

	// 3. 检查邮箱是否已存在
	err = l.svcCtx.DB.Where("email = ?", in.Email).First(&existUser).Error
	if err == nil {
		return &user.RegisterResp{
			Code:    1006,
			Message: "邮箱已被注册",
		}, nil
	} else if err != gorm.ErrRecordNotFound {
		l.Logger.Error("检查邮箱失败:", err)
		return &user.RegisterResp{
			Code:    1007,
			Message: "系统错误",
		}, nil
	}

	// 4. 密码加密
	hasher := md5.New()
	hasher.Write([]byte(in.Password))
	hashedPassword := fmt.Sprintf("%x", hasher.Sum(nil))

	// 5. 创建用户
	newUser := model.User{
		Username: in.Username,
		Password: hashedPassword,
		Email:    in.Email,
		Status:   1,
	}

	err = l.svcCtx.DB.Create(&newUser).Error
	if err != nil {
		l.Logger.Error("创建用户失败:", err)
		return &user.RegisterResp{
			Code:    1008,
			Message: "注册失败",
		}, nil
	}

	return &user.RegisterResp{
		Code:    0,
		Message: "注册成功",
		Data: &user.UserInfo{
			Id:        newUser.ID,
			Username:  newUser.Username,
			Email:     newUser.Email,
			Status:    newUser.Status,
			CreatedAt: newUser.CreatedAt.Unix(),
			UpdatedAt: newUser.UpdatedAt.Unix(),
		},
	}, nil
}
