package v1

import "github.com/gogf/gf/v2/frame/g"

type LoginReq struct {
	g.Meta      `path:"/login" tags:"Passport" method:"get" summary:"You first login api"`
	RedirectURI string `json:"redirect_uri"`
}

type LoginRes struct {
	g.Meta `mime:"text/html" example:"string"`
}

type LoginCallbackReq struct {
	g.Meta `path:"/login/callback" tags:"Passport" method:"get" summary:"You first login callback api"`
	Code   string `json:"code"`
}

type LoginCallbackRes struct {
	g.Meta `mime:"text/html" example:"string"`
}

type LogoutReq struct {
	g.Meta `path:"/logout" tags:"Passport" method:"get" summary:"You logout api"`
}

type LogoutRes struct {
	g.Meta `mime:"text/html" example:"string"`
}
