// pkg/middleware/jwt.gopackage middleware

package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type contextKey string

const userIdKey contextKey = "user_id"

type Claims struct {
	UserId   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// JwtAuth 创建JWT认证中间件
// secret: JWT密钥
// 返回gin.HandlerFunc类型的中间件函数
func JwtAuth(secret string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth == "" {
				httpx.ErrorCtx(r.Context(), w, errors.New("authorization header required"))
				return
			}

			// 支持两种格式： "Bearer <token>" 或直接 "<token>"
			tokenString := auth
			if strings.HasPrefix(auth, "Bearer ") {
				tokenString = strings.TrimPrefix(auth, "Bearer ")
			}

			// 添加调试日志
			logx.Infof("JWT Auth: parsing token, secret length: %d, token length: %d", len(secret), len(tokenString))

			token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
				return []byte(secret), nil
			})

			if err != nil {
				logx.Errorf("JWT Auth: token parse error: %v", err)
				httpx.ErrorCtx(r.Context(), w, errors.New("invalid token"))
				return
			}

			if !token.Valid {
				logx.Errorf("JWT Auth: token not valid")
				httpx.ErrorCtx(r.Context(), w, errors.New("invalid token"))
				return
			}

			if claims, ok := token.Claims.(*Claims); ok {
				logx.Infof("JWT Auth: token valid, user_id: %d", claims.UserId)
				// 将用户ID放入request context
				ctx := r.Context()
				ctx = context.WithValue(ctx, userIdKey, claims.UserId)
				r = r.WithContext(ctx)
			}

			next(w, r)
		}
	}
}

// GetUserIdFromContext 从context中获取用户ID
func GetUserIdFromContext(ctx context.Context) (int64, bool) {
	userIdValue := ctx.Value(userIdKey)
	if userIdValue == nil {
		return 0, false
	}
	userId, ok := userIdValue.(int64)
	return userId, ok && userId > 0
}
