package passport

import (
	"context"
	"net/http"
	"server/internal/consts"
	"server/internal/service/passport"

	"github.com/gogf/gf/v2/frame/g"

	"server/api/passport/v1"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	r := g.RequestFromCtx(ctx)
	r.Session.Set(consts.RedirectURIKey, req.RedirectURI)
	r.Response.RedirectTo(passport.Redirect("state"), http.StatusFound)

	return &v1.LoginRes{}, nil
}
