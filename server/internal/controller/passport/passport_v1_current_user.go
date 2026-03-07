package passport

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/frame/g"

	v1 "server/api/passport/v1"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/utility/authctx"
)

func (c *ControllerV1) CurrentUser(ctx context.Context, req *v1.CurrentUserReq) (res *v1.CurrentUserRes, err error) {
	r := g.RequestFromCtx(ctx)
	sessionVal, _ := r.Session.Get(consts.UserIdKey)
	userUuid := strings.TrimSpace(sessionVal.String())
	if userUuid == "" {
		return &v1.CurrentUserRes{LoggedIn: false, IsRoot: false}, nil
	}

	var user entity.Users
	if err = dao.Users.Ctx(ctx).
		Where(dao.Users.Columns().Uuid, userUuid).
		Limit(1).
		Scan(&user); err != nil {
		return nil, err
	}

	type walletRow struct {
		Balance int64 `json:"balance"`
	}
	var wallet *walletRow
	if err = dao.WalletAccounts.Ctx(ctx).
		Where(dao.WalletAccounts.Columns().UserId, userUuid).
		Fields(dao.WalletAccounts.Columns().Balance).
		Limit(1).
		Scan(&wallet); err != nil {
		return nil, err
	}

	points := int64(0)
	if wallet != nil {
		points = wallet.Balance
	}

	resolvedUuid := strings.TrimSpace(user.Uuid)
	if resolvedUuid == "" {
		resolvedUuid = userUuid
	}

	return &v1.CurrentUserRes{
		LoggedIn: true,
		IsRoot:   authctx.IsRootEmail(user.Email),
		User: &v1.PassportCurrentUser{
			Uuid:   resolvedUuid,
			Name:   strings.TrimSpace(user.Name),
			Email:  strings.TrimSpace(user.Email),
			Avatar: strings.TrimSpace(user.Avatar),
			Points: points,
		},
	}, nil
}
