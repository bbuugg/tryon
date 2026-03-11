package passport

import (
	"context"
	"fmt"
	"net/http"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/service/passport"

	v1 "server/api/passport/v1"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
)

func (c *ControllerV1) LoginCallback(ctx context.Context, req *v1.LoginCallbackReq) (res *v1.LoginCallbackRes, err error) {
	r := g.RequestFromCtx(ctx)
	v, _ := r.Session.Get(consts.RedirectURIKey, "/")
	redirectURI := v.String()
	if redirectURI == "" {
		redirectURI = "/"
	}
	inviteSessionVal, _ := r.Session.Get(consts.InviteCodeSessionKey)
	inviteCode := normalizeInviteCode(inviteSessionVal.String())
	if req.Code == "" {
		r.Response.RedirectTo(redirectURI, http.StatusFound)
		return nil, nil
	}

	token, err := passport.Exchange(context.Background(), req.Code)
	if err != nil {
		r.Response.RedirectTo(redirectURI, http.StatusFound)
		return nil, nil
	}

	info, err := passport.GetUserInfo(token)
	if err != nil || info == nil || info.Uuid == "" {
		r.Response.WriteStatus(http.StatusBadRequest)
		r.Response.WriteJson(g.Map{"code": 400, "message": "bad request", "data": nil})
		return
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := gtime.Now()
		userCols := dao.Users.Columns()
		walletCols := dao.WalletAccounts.Columns()
		ledgerCols := dao.WalletLedger.Columns()
		type wallet struct {
			Balance int64 `json:"balance"`
		}
		creditWallet := func(userUuid string, amount int64, changeType string, bizType string, bizId string) error {
			if amount <= 0 {
				return nil
			}

			if _, err = tx.Model(dao.WalletAccounts.Table()).InsertIgnore(g.Map{
				walletCols.UserId:    userUuid,
				walletCols.Balance:   0,
				walletCols.CreatedAt: now,
				walletCols.UpdatedAt: now,
			}); err != nil {
				return err
			}

			var row *wallet
			if err = tx.Model(dao.WalletAccounts.Table()).
				Where(walletCols.UserId, userUuid).
				Where(fmt.Sprintf("%s IS NULL", walletCols.DeletedAt)).
				LockUpdate().
				Fields(walletCols.Balance).
				Scan(&row); err != nil {
				return err
			}

			balanceBefore := int64(0)
			if row != nil {
				balanceBefore = row.Balance
			}
			balanceAfter := balanceBefore + amount

			if _, err = tx.Model(dao.WalletAccounts.Table()).Where(walletCols.UserId, userUuid).Increment(walletCols.Balance, amount); err != nil {
				return err
			}

			orderNo := uuid.Must(uuid.NewV7()).String()
			_, err = tx.Model(dao.WalletLedger.Table()).Insert(g.Map{
				ledgerCols.OrderNo:       orderNo,
				ledgerCols.UserId:        userUuid,
				ledgerCols.ChangeType:    changeType,
				ledgerCols.Direction:     consts.WalletDirectionCredit,
				ledgerCols.Amount:        amount,
				ledgerCols.BalanceBefore: balanceBefore,
				ledgerCols.BalanceAfter:  balanceAfter,
				ledgerCols.BizType:       bizType,
				ledgerCols.BizId:         bizId,
				ledgerCols.CreatedAt:     now,
				ledgerCols.UpdatedAt:     now,
			})
			return err
		}
		ownInviteCode := generateInviteCode(info.Uuid)
		inviter, err := resolveInviterByCode(ctx, tx, inviteCode, info.Uuid)
		if err != nil {
			return err
		}
		invitedBy := ""
		if inviter != nil {
			invitedBy = inviter.Uuid
		}

		insertData := g.Map{
			userCols.Uuid:       info.Uuid,
			userCols.Name:       info.Nickname,
			userCols.Email:      info.Email,
			userCols.Avatar:     info.Avatar,
			userCols.InviteCode: ownInviteCode,
			userCols.CreatedAt:  now,
			userCols.UpdatedAt:  now,
		}
		if invitedBy != "" {
			insertData[userCols.InvitedBy] = invitedBy
		}

		insertResult, err := tx.Model(dao.Users.Table()).InsertIgnore(insertData)
		if err != nil {
			return err
		}
		isNewUser := false
		if insertResult != nil {
			if affected, _ := insertResult.RowsAffected(); affected > 0 {
				isNewUser = true
			}
		}

		if _, err = tx.Model(dao.Users.Table()).Where(userCols.Uuid, info.Uuid).Update(g.Map{
			userCols.Name:      info.Nickname,
			userCols.Email:     info.Email,
			userCols.Avatar:    info.Avatar,
			userCols.UpdatedAt: now,
		}); err != nil {
			return err
		}

		if _, err = ensureUserInviteCode(ctx, tx, info.Uuid); err != nil {
			return err
		}

		if !isNewUser {
			return nil
		}

		registerBonusAmount := resolveRegisterBonusAmount(invitedBy)
		if err = creditWallet(info.Uuid, registerBonusAmount, consts.WalletChangeTypeRegisterBonus, consts.WalletBizTypeRegisterBonus, info.Uuid); err != nil {
			return err
		}

		inviterRewardAmount := resolveInviterRewardAmount(invitedBy)
		if inviterRewardAmount > 0 {
			if err = creditWallet(invitedBy, inviterRewardAmount, consts.WalletChangeTypeInviteReward, consts.WalletBizTypeInviteReward, info.Uuid); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		r.Response.RedirectTo(redirectURI, http.StatusFound)
		return nil, nil
	}

	r.Session.Set(consts.UserIdKey, info.Uuid)
	r.Session.Set(consts.InviteCodeSessionKey, "")
	r.Response.RedirectTo(redirectURI, http.StatusFound)

	return nil, nil
}
