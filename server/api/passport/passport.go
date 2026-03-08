// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package passport

import (
	"context"

	v1 "server/api/passport/v1"
)

type IPassportV1 interface {
	Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error)
	LoginCallback(ctx context.Context, req *v1.LoginCallbackReq) (res *v1.LoginCallbackRes, err error)
	Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error)
	CurrentUser(ctx context.Context, req *v1.CurrentUserReq) (res *v1.CurrentUserRes, err error)
	AcceptAgreement(ctx context.Context, req *v1.AcceptAgreementReq) (res *v1.AcceptAgreementRes, err error)
}
