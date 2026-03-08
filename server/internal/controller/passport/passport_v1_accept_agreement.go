package passport

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	v1 "server/api/passport/v1"
	"server/internal/dao"
	"server/utility/authctx"
)

func (c *ControllerV1) AcceptAgreement(ctx context.Context, req *v1.AcceptAgreementReq) (res *v1.AcceptAgreementRes, err error) {
	userUuid := strings.TrimSpace(authctx.GetUserUuid(ctx))
	if userUuid == "" {
		return nil, gerror.New("请先登录")
	}

	cols := dao.Users.Columns()
	_, err = dao.Users.Ctx(ctx).
		Where(cols.Uuid, userUuid).
		Where(fmt.Sprintf("%s IS NULL", cols.DeletedAt)).
		Where(fmt.Sprintf("%s IS NULL", cols.AgreementAcceptedAt)).
		Data(g.Map{
			cols.AgreementAcceptedAt: gtime.Now(),
			cols.UpdatedAt:           gtime.Now(),
		}).
		Update()
	if err != nil {
		return nil, err
	}

	return &v1.AcceptAgreementRes{HasAcceptedAgreement: true}, nil
}
