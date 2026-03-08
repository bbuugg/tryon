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

type CurrentUserReq struct {
	g.Meta `path:"/api/passport/me" tags:"Passport" method:"get" summary:"Get current login user and points"`
}

type PassportCurrentUser struct {
	Uuid   string `json:"uuid"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Avatar string `json:"avatar"`
	Points int64  `json:"points"`
}

type CurrentUserRes struct {
	LoggedIn             bool                 `json:"loggedIn"`
	IsRoot               bool                 `json:"isRoot"`
	IsDisabled           bool                 `json:"isDisabled"`
	HasAcceptedAgreement bool                 `json:"hasAcceptedAgreement"`
	User                 *PassportCurrentUser `json:"user,omitempty"`
}

type AcceptAgreementReq struct {
	g.Meta `path:"/api/passport/agreement/accept" tags:"Passport" method:"post" summary:"Accept privacy policy and disclaimer"`
}

type AcceptAgreementRes struct {
	HasAcceptedAgreement bool `json:"hasAcceptedAgreement"`
}
