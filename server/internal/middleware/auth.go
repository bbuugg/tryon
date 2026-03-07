package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"server/internal/consts"
	"server/internal/dao"
	"server/utility/authctx"
)

func RequireLogin(r *ghttp.Request) {
	_, _, ok := ensureAuthenticatedRequest(r)
	if !ok {
		return
	}

	r.Middleware.Next()
}

func RequireRoot(r *ghttp.Request) {
	_, isRoot, ok := ensureAuthenticatedRequest(r)
	if !ok {
		return
	}
	if !isRoot {
		writeErrorResponse(r, http.StatusForbidden, "仅 root 用户可操作")
		return
	}

	r.Middleware.Next()
}

func ensureAuthenticatedRequest(r *ghttp.Request) (string, bool, bool) {
	sessionVal, _ := r.Session.Get(consts.UserIdKey)
	userUuid := strings.TrimSpace(sessionVal.String())
	if userUuid == "" {
		writeErrorResponse(r, http.StatusUnauthorized, "请先登录")
		return "", false, false
	}

	isRoot, err := resolveUserRootState(r.GetCtx(), userUuid)
	if err != nil {
		writeErrorResponse(r, http.StatusInternalServerError, "用户权限读取失败，请稍后重试")
		return "", false, false
	}

	authctx.SetRequestAuth(r, userUuid, isRoot)
	return userUuid, isRoot, true
}

func resolveUserRootState(ctx context.Context, userUuid string) (bool, error) {
	type userRow struct {
		Email string `json:"email"`
	}

	var user *userRow
	if err := dao.Users.Ctx(ctx).
		Where(dao.Users.Columns().Uuid, userUuid).
		Fields(dao.Users.Columns().Email).
		Limit(1).
		Scan(&user); err != nil {
		return false, err
	}
	if user == nil {
		return false, nil
	}

	return authctx.IsRootEmail(user.Email), nil
}

func writeErrorResponse(r *ghttp.Request, status int, message string) {
	r.Response.WriteStatus(status)
	r.Response.WriteJsonExit(g.Map{
		"code":    status,
		"message": message,
	})
}
