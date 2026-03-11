package passport

import (
	"context"
	"fmt"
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
		return &v1.CurrentUserRes{LoggedIn: false, IsRoot: false, IsDisabled: false}, nil
	}

	var user entity.Users
	userCols := dao.Users.Columns()
	if err = dao.Users.Ctx(ctx).
		Where(userCols.Uuid, userUuid).
		Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
		Limit(1).
		Scan(&user); err != nil {
		return nil, err
	}
	if user.Id == 0 {
		return &v1.CurrentUserRes{LoggedIn: false, IsRoot: false, IsDisabled: false}, nil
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

	inviteCode := normalizeInviteCode(user.InviteCode)
	if inviteCode == "" {
		inviteCode, err = ensureUserInviteCodeWithoutTx(ctx, resolvedUuid)
		if err != nil {
			return nil, err
		}
	}

	inviteCount, err := dao.Users.Ctx(ctx).
		Where(userCols.InvitedBy, resolvedUuid).
		Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
		Count()
	if err != nil {
		return nil, err
	}

	invitedBy := strings.TrimSpace(user.InvitedBy)
	if invitedBy != "" {
		type inviterRow struct {
			InviteCode string `json:"invite_code"`
		}
		var inviter *inviterRow
		if err = dao.Users.Ctx(ctx).
			Fields(userCols.InviteCode).
			Where(userCols.Uuid, invitedBy).
			Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
			Limit(1).
			Scan(&inviter); err != nil {
			return nil, err
		}
		if inviter != nil {
			if normalizedInviterCode := normalizeInviteCode(inviter.InviteCode); normalizedInviterCode != "" {
				invitedBy = normalizedInviterCode
			}
		}
	}

	return &v1.CurrentUserRes{
		LoggedIn:   true,
		IsRoot:     authctx.IsRootEmail(user.Email),
		IsDisabled: user.IsDisabled > 0,
		User: &v1.PassportCurrentUser{
			Uuid:        resolvedUuid,
			Name:        strings.TrimSpace(user.Name),
			Email:       strings.TrimSpace(user.Email),
			Avatar:      strings.TrimSpace(user.Avatar),
			Points:      points,
			InviteCode:  inviteCode,
			InviteCount: int64(inviteCount),
			InviteLink:  buildInviteLink(getAppBaseURL(ctx), inviteCode),
			InvitedBy:   invitedBy,
		},
	}, nil
}
