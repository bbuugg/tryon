package passport

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"server/internal/consts"
	"server/internal/dao"
)

const defaultAppURL = "http://localhost:5173"

type inviteUserRow struct {
	Uuid       string `json:"uuid"`
	InviteCode string `json:"invite_code"`
}

func normalizeInviteCode(code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return ""
	}

	var builder strings.Builder
	builder.Grow(len(code))
	for _, char := range code {
		switch {
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char - ('a' - 'A'))
		case char >= 'A' && char <= 'Z':
			builder.WriteRune(char)
		}
	}

	return builder.String()
}

func generateInviteCode(userUuid string) string {
	return normalizeInviteCode(userUuid)
}

func ensureUserInviteCode(_ context.Context, tx gdb.TX, userUuid string) (string, error) {
	userUuid = strings.TrimSpace(userUuid)
	if userUuid == "" {
		return "", nil
	}

	userCols := dao.Users.Columns()
	var row *inviteUserRow
	if err := tx.Model(dao.Users.Table()).
		Fields(userCols.InviteCode).
		Where(userCols.Uuid, userUuid).
		Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
		Limit(1).
		Scan(&row); err != nil {
		return "", err
	}

	if row != nil {
		inviteCode := normalizeInviteCode(row.InviteCode)
		if inviteCode != "" {
			return inviteCode, nil
		}
	}

	inviteCode := generateInviteCode(userUuid)
	if inviteCode == "" {
		return "", nil
	}

	_, err := tx.Model(dao.Users.Table()).
		Data(g.Map{userCols.InviteCode: inviteCode}).
		Where(userCols.Uuid, userUuid).
		Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
		Where(fmt.Sprintf("(%s = '' OR %s IS NULL)", userCols.InviteCode, userCols.InviteCode)).
		Update()
	if err != nil {
		return "", err
	}

	return inviteCode, nil
}

func ensureUserInviteCodeWithoutTx(ctx context.Context, userUuid string) (string, error) {
	userUuid = strings.TrimSpace(userUuid)
	if userUuid == "" {
		return "", nil
	}

	userCols := dao.Users.Columns()
	var row *inviteUserRow
	if err := dao.Users.Ctx(ctx).
		Fields(userCols.InviteCode).
		Where(userCols.Uuid, userUuid).
		Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
		Limit(1).
		Scan(&row); err != nil {
		return "", err
	}

	if row != nil {
		inviteCode := normalizeInviteCode(row.InviteCode)
		if inviteCode != "" {
			return inviteCode, nil
		}
	}

	inviteCode := generateInviteCode(userUuid)
	if inviteCode == "" {
		return "", nil
	}

	_, err := dao.Users.Ctx(ctx).
		Data(g.Map{userCols.InviteCode: inviteCode}).
		Where(userCols.Uuid, userUuid).
		Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
		Where(fmt.Sprintf("(%s = '' OR %s IS NULL)", userCols.InviteCode, userCols.InviteCode)).
		Update()
	if err != nil {
		return "", err
	}

	return inviteCode, nil
}

func resolveInviterByCode(_ context.Context, tx gdb.TX, inviteCode string, currentUserUuid string) (*inviteUserRow, error) {
	inviteCode = normalizeInviteCode(inviteCode)
	currentUserUuid = strings.TrimSpace(currentUserUuid)
	if inviteCode == "" {
		return nil, nil
	}

	userCols := dao.Users.Columns()
	var inviter *inviteUserRow
	if err := tx.Model(dao.Users.Table()).
		Fields(userCols.Uuid, userCols.InviteCode).
		Where(userCols.InviteCode, inviteCode).
		Where(fmt.Sprintf("%s IS NULL", userCols.DeletedAt)).
		Limit(1).
		Scan(&inviter); err != nil {
		return nil, err
	}

	if inviter == nil {
		return nil, nil
	}

	inviter.Uuid = strings.TrimSpace(inviter.Uuid)
	inviter.InviteCode = normalizeInviteCode(inviter.InviteCode)
	if inviter.Uuid == "" || inviter.Uuid == currentUserUuid || inviter.InviteCode == "" {
		return nil, nil
	}

	return inviter, nil
}

func getAppBaseURL(ctx context.Context) string {
	baseURL := strings.TrimSpace(g.Cfg().MustGet(ctx, "app.url", defaultAppURL).String())
	if baseURL == "" {
		return defaultAppURL
	}
	return baseURL
}

func buildInviteLink(baseURL string, inviteCode string) string {
	inviteCode = normalizeInviteCode(inviteCode)
	if inviteCode == "" {
		return ""
	}

	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		baseURL = defaultAppURL
	}

	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		parsed, _ = url.Parse(defaultAppURL)
	}
	if parsed == nil {
		return ""
	}
	if strings.TrimSpace(parsed.Path) == "" {
		parsed.Path = "/"
	}

	query := parsed.Query()
	query.Set(consts.InviteCodeQueryKey, inviteCode)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func resolveRegisterBonusAmount(invitedBy string) int64 {
	if strings.TrimSpace(invitedBy) != "" {
		return consts.InvitedRegisterBonusAmount
	}
	return consts.RegisterBonusAmount
}

func resolveInviterRewardAmount(invitedBy string) int64 {
	if strings.TrimSpace(invitedBy) == "" {
		return 0
	}
	return consts.InviteRewardAmount
}
