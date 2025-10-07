package logic

import (
	"context"
	"crypto/md5"
	"fmt"
	"time"

	"HallloIM/cmd/user/rpc/internal/model"
	"HallloIM/cmd/user/rpc/internal/svc"
	"HallloIM/pkg/proto/pb_user/user"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 用户登录
func (l *LoginLogic) Login(in *user.LoginReq) (*user.LoginResp, error) {
	// 参数验证
	if in.Username == "" || in.Password == "" {
		return &user.LoginResp{
			Code:    1001,
			Message: "用户名和密码不能为空",
		}, nil
	}

	// 查找用户
	var existingUser model.User
	err := l.svcCtx.DB.Where("username = ?", in.Username).First(&existingUser).Error
	if err != nil {
		l.Logger.Error("查找用户失败:", err)
		return &user.LoginResp{
			Code:    1002,
			Message: "用户名或密码错误",
		}, nil
	}

	// 验证密码
	hashedPassword := fmt.Sprintf("%x", md5.Sum([]byte(in.Password)))
	if existingUser.Password != hashedPassword {
		return &user.LoginResp{
			Code:    1003,
			Message: "用户名或密码错误",
		}, nil
	}

	// 检查用户状态
	if existingUser.Status != 1 {
		return &user.LoginResp{
			Code:    1004,
			Message: "用户已被禁用",
		}, nil
	}

	// 生成JWT令牌
	token, err := l.generateJWT(existingUser.ID, existingUser.Username)
	if err != nil {
		l.Logger.Error("生成JWT令牌失败:", err)
		return &user.LoginResp{
			Code:    1005,
			Message: "登录失败",
		}, nil
	}

	// 返回登录结果
	return &user.LoginResp{
		Code:    0,
		Message: "登录成功",
		Token:   token,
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

// 生成JWT令牌
func (l *LoginLogic) generateJWT(userID int64, username string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24 * 7).Unix(), // 7天过期
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(l.svcCtx.Config.JWT.AccessSecret)) // 使用配置中的secret
}
