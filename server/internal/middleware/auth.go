package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"

	"server/internal/consts"
	"server/internal/dao"
	"server/utility/authctx"
)

func RequireLogin(r *ghttp.Request) {
	_, _, isDisabled, _, ok := ensureAuthenticatedRequest(r)
	if !ok {
		return
	}
	if isDisabled {
		writeErrorResponse(r, http.StatusForbidden, "当前账号已被禁用")
		return
	}

	r.Middleware.Next()
}

func RequireAcceptedAgreement(r *ghttp.Request) {
	_, _, isDisabled, hasAcceptedAgreement, ok := ensureAuthenticatedRequest(r)
	if !ok {
		return
	}
	if isDisabled {
		writeErrorResponse(r, http.StatusForbidden, "当前账号已被禁用")
		return
	}
	if !hasAcceptedAgreement {
		writeErrorResponse(r, http.StatusForbidden, "请先阅读并同意隐私政策与免责声明")
		return
	}

	r.Middleware.Next()
}

func RequireRoot(r *ghttp.Request) {
	_, isRoot, isDisabled, _, ok := ensureAuthenticatedRequest(r)
	if !ok {
		return
	}
	if isDisabled {
		writeErrorResponse(r, http.StatusForbidden, "当前账号已被禁用")
		return
	}
	if !isRoot {
		writeErrorResponse(r, http.StatusForbidden, "仅 root 用户可操作")
		return
	}

	r.Middleware.Next()
}

func ensureAuthenticatedRequest(r *ghttp.Request) (string, bool, bool, bool, bool) {
	sessionVal, _ := r.Session.Get(consts.UserIdKey)
	userUuid := strings.TrimSpace(sessionVal.String())
	if userUuid == "" {
		writeErrorResponse(r, http.StatusUnauthorized, "请先登录")
		return "", false, false, false, false
	}

	isRoot, isDisabled, hasAcceptedAgreement, err := resolveUserAuthState(r.GetCtx(), userUuid)
	if err != nil {
		writeErrorResponse(r, http.StatusInternalServerError, "用户权限读取失败，请稍后重试")
		return "", false, false, false, false
	}

	authctx.SetRequestAuth(r, userUuid, isRoot, isDisabled, hasAcceptedAgreement)
	return userUuid, isRoot, isDisabled, hasAcceptedAgreement, true
}

func resolveUserAuthState(ctx context.Context, userUuid string) (bool, bool, bool, error) {
	type userRow struct {
		Email               string      `json:"email"`
		IsDisabled          int         `json:"isDisabled"`
		AgreementAcceptedAt *gtime.Time `json:"agreementAcceptedAt"`
	}

	var user *userRow
	cols := dao.Users.Columns()
	if err := dao.Users.Ctx(ctx).
		Where(cols.Uuid, userUuid).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		Fields(cols.Email, cols.IsDisabled, cols.AgreementAcceptedAt).
		Limit(1).
		Scan(&user); err != nil {
		return false, false, false, err
	}
	if user == nil {
		return false, false, false, nil
	}

	return authctx.IsRootEmail(user.Email), user.IsDisabled > 0, user.AgreementAcceptedAt != nil, nil
}

func writeErrorResponse(r *ghttp.Request, status int, message string) {
	r.Response.WriteStatus(status)
	r.Response.WriteJsonExit(g.Map{
		"code":    status,
		"message": message,
	})
}
