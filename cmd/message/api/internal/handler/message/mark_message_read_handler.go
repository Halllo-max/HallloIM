package message

import (
	"net/http"

	"HallloIM/cmd/message/api/internal/logic/message"
	"HallloIM/cmd/message/api/internal/svc"
	"HallloIM/cmd/message/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func MarkMessageReadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MarkMessageReadReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := message.NewMarkMessageReadLogic(r.Context(), svcCtx)
		resp, err := l.MarkMessageRead(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
