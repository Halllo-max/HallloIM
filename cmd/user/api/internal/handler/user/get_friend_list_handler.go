package user

import (
	"net/http"

	"HallloIM/cmd/user/api/internal/logic/user"
	"HallloIM/cmd/user/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetFriendListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := user.NewGetFriendListLogic(r.Context(), svcCtx)
		resp, err := l.GetFriendList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
