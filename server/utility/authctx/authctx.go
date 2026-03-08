package authctx

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"server/internal/consts"
)

func IsRootEmail(email string) bool {
	return strings.EqualFold(strings.TrimSpace(email), strings.TrimSpace(consts.RootUserEmail))
}

func SetRequestAuth(r *ghttp.Request, userUuid string, isRoot bool, isDisabled bool, hasAcceptedAgreement bool) {
	r.SetCtxVar(consts.CtxUserUuidKey, strings.TrimSpace(userUuid))
	r.SetCtxVar(consts.CtxUserIsRootKey, isRoot)
	r.SetCtxVar(consts.CtxUserIsDisabledKey, isDisabled)
	r.SetCtxVar(consts.CtxUserHasAcceptedAgreementKey, hasAcceptedAgreement)
}

func GetUserUuid(ctx context.Context) string {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return ""
	}

	if userUuid := strings.TrimSpace(r.GetCtxVar(consts.CtxUserUuidKey).String()); userUuid != "" {
		return userUuid
	}

	sessionVal, _ := r.Session.Get(consts.UserIdKey)
	return strings.TrimSpace(sessionVal.String())
}

func GetIsRoot(ctx context.Context) bool {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return false
	}
	return r.GetCtxVar(consts.CtxUserIsRootKey, false).Bool()
}

func GetIsDisabled(ctx context.Context) bool {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return false
	}
	return r.GetCtxVar(consts.CtxUserIsDisabledKey, false).Bool()
}

func GetHasAcceptedAgreement(ctx context.Context) bool {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return false
	}
	return r.GetCtxVar(consts.CtxUserHasAcceptedAgreementKey, false).Bool()
}
