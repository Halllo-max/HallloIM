package user

import (
	"net/http"

	"HallloIM/cmd/user/api/internal/logic/user"
	"HallloIM/cmd/user/api/internal/svc"
	"HallloIM/cmd/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func AddFriendHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AddFriendReq
		if err := httpx.Parse(r, &req); err != nil {
			// 添加详细的错误日志
			logx.Errorf("Failed to parse AddFriend request: %v, Content-Type: %s", err, r.Header.Get("Content-Type"))
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := user.NewAddFriendLogic(r.Context(), svcCtx)
		resp, err := l.AddFriend(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
