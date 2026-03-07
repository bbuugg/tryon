package passport

import (
	"context"
	"net/http"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/service/passport"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"

	v1 "server/api/passport/v1"
)

const registerBonusAmount int64 = 1000

func (c *ControllerV1) LoginCallback(ctx context.Context, req *v1.LoginCallbackReq) (res *v1.LoginCallbackRes, err error) {
	r := g.RequestFromCtx(ctx)
	v, _ := r.Session.Get(consts.RedirectURIKey, "/")
	redirectURI := v.String()
	if redirectURI == "" {
		redirectURI = "/"
	}
	if req.Code == "" {
		r.Response.RedirectTo(redirectURI, http.StatusFound)
		return &v1.LoginCallbackRes{}, nil
	}

	token, err := passport.Exchange(context.Background(), req.Code)
	if err != nil {
		r.Response.RedirectTo(redirectURI, http.StatusFound)
		return &v1.LoginCallbackRes{}, nil
	}

	info, err := passport.GetUserInfo(token)
	if err != nil || info == nil || info.Uuid == "" {
		r.Response.WriteStatus(http.StatusBadRequest)
		r.Response.WriteJson(g.Map{"code": 400, "message": "bad request", "data": nil})
		return
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := gtime.Now()
		insertResult, err := tx.Model(dao.Users.Table()).InsertIgnore(g.Map{
			"uuid":       info.Uuid,
			"name":       info.Nickname,
			"email":      info.Email,
			"avatar":     info.Avatar,
			"created_at": now,
			"updated_at": now,
		})
		if err != nil {
			return err
		}
		isNewUser := false
		if insertResult != nil {
			if affected, _ := insertResult.RowsAffected(); affected > 0 {
				isNewUser = true
			}
		}

		if _, err = tx.Model(dao.Users.Table()).Where("uuid = ?", info.Uuid).Update(g.Map{
			"name":       info.Nickname,
			"email":      info.Email,
			"avatar":     info.Avatar,
			"updated_at": now,
		}); err != nil {
			return err
		}

		if !isNewUser {
			return nil
		}

		if _, err = tx.Model(dao.WalletAccounts.Table()).InsertIgnore(g.Map{
			"user_id":    info.Uuid,
			"balance":    0,
			"created_at": now,
			"updated_at": now,
		}); err != nil {
			return err
		}

		type wallet struct {
			Balance int64 `json:"balance"`
		}
		var row *wallet
		if err = tx.Model(dao.WalletAccounts.Table()).Where("user_id = ?", info.Uuid).LockUpdate().Fields("balance").Scan(&row); err != nil {
			return err
		}
		balanceBefore := int64(0)
		if row != nil {
			balanceBefore = row.Balance
		}
		balanceAfter := balanceBefore + registerBonusAmount

		if _, err = tx.Model(dao.WalletAccounts.Table()).Where("user_id = ?", info.Uuid).Increment("balance", registerBonusAmount); err != nil {
			return err
		}

		orderNo := uuid.Must(uuid.NewV7()).String()
		_, err = tx.Model(dao.WalletLedger.Table()).Insert(g.Map{
			"order_no":       orderNo,
			"user_id":        info.Uuid,
			"change_type":    "register_bonus",
			"direction":      "credit",
			"amount":         registerBonusAmount,
			"balance_before": balanceBefore,
			"balance_after":  balanceAfter,
			"biz_type":       "register_bonus",
			"biz_id":         info.Uuid,
			"created_at":     now,
			"updated_at":     now,
		})
		return err
	})
	if err != nil {
		r.Response.RedirectTo(redirectURI, http.StatusFound)
		return &v1.LoginCallbackRes{}, nil
	}

	r.Session.Set(consts.UserIdKey, info.Uuid)
	r.Response.RedirectTo(redirectURI, http.StatusFound)

	return &v1.LoginCallbackRes{}, nil
}
