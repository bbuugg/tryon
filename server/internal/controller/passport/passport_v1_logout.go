package passport

import (
	"context"
	"net/http"
	"server/internal/consts"
	"server/internal/service/passport"

	"github.com/gogf/gf/v2/frame/g"

	"server/api/passport/v1"
)

func (c *ControllerV1) Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error) {
	r := g.RequestFromCtx(ctx)
	redirectURI := r.Get(consts.RedirectURIKey).String()
	if redirectURI == "" {
		redirectURI = r.Referer()
	}

	r.Session.RemoveAll()

	r.Response.RedirectTo(passport.Logout(redirectURI), http.StatusFound)

	return nil, nil
}
