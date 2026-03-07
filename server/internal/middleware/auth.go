package middleware

import (
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"server/internal/consts"
)

func RequireLogin(r *ghttp.Request) {
	sessionVal, _ := r.Session.Get(consts.UserIdKey)
	userUuid := strings.TrimSpace(sessionVal.String())
	if userUuid == "" {
		r.Response.WriteStatus(http.StatusUnauthorized)
		r.Response.WriteJsonExit(g.Map{
			"code":    http.StatusUnauthorized,
			"message": "请先登录",
		})
		return
	}

	r.Middleware.Next()
}