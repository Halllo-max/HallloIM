package message

import (
	"net/http"

	"HallloIM/cmd/message/api/internal/logic/message"
	"HallloIM/cmd/message/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetConversationsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := message.NewGetConversationsLogic(r.Context(), svcCtx)
		resp, err := l.GetConversations()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
