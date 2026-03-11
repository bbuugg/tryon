package tryon

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
)

var aliyunQwenDisableModelCodes = map[string]struct{}{
	"400-Arrearage":                    {},
	"403-AllocationQuota.FreeTierOnly": {},
	"Arrearage":                        {},
}

var aliyunQwenDisableModelCodeAndMessages = map[string]struct{}{
	aliyunQwenErrorLookupKey("429-Throttling.AllocationQuota", "Free allocated quota exceeded."): {},
}

var aliyunQwenDisableModelMessages = map[string]struct{}{
	"The free tier of the model has been exhausted. If you wish to continue access the model on a paid basis, please disable the \"use free tier only\" mode in the management console.": {},
}

var volcengineDisableModelCodes = map[string]struct{}{
	"AccountOverdueError":            {},
	"OperationDenied.ServiceOverdue": {},
	"SetLimitExceeded":               {},
}

var volcengineDisableModelMessagePrefixesByCode = map[string][]string{
	"QuotaExceeded": {
		"Your account ",
		"You have exceeded the 5-hour/weekly/monthly usage quota.",
	},
}

func tryAutoDisableTryOnModel(ctx context.Context, modelItem *entity.AiModel, err error) {
	if modelItem == nil || modelItem.Id == 0 || !shouldDisableTryOnModelOnError(err) {
		return
	}

	if disableErr := disableTryOnModel(ctx, modelItem.Id); disableErr != nil {
		g.Log().Errorf(ctx, "failed to auto-disable try-on model, taskNo=%s, providerKey=%s, modelId=%d, modelKey=%s, err=%v", getTryOnTaskNo(err), getTryOnErrorProviderKey(err), modelItem.Id, strings.TrimSpace(modelItem.ModelKey), disableErr)
		return
	}

	modelItem.Status = 0
	modelItem.IsDefault = 0
	g.Log().Warningf(ctx, "auto-disabled try-on model due to quota exhaustion, taskNo=%s, providerKey=%s, modelId=%d, modelKey=%s", getTryOnTaskNo(err), getTryOnErrorProviderKey(err), modelItem.Id, strings.TrimSpace(modelItem.ModelKey))
}

func disableTryOnModel(ctx context.Context, modelID uint64) error {
	if modelID == 0 {
		return nil
	}

	modelCols := dao.AiModel.Columns()
	_, err := dao.AiModel.Ctx(ctx).Data(g.Map{
		modelCols.Status:    0,
		modelCols.IsDefault: 0,
		modelCols.UpdatedAt: gtime.Now(),
	}).
		Where(modelCols.Id, modelID).
		Where(fmt.Sprintf("%s IS NULL", modelCols.DeletedAt)).
		Update()
	return err
}

func shouldDisableTryOnModelOnError(err error) bool {
	var userErr *tryOnUserFacingError
	if !errors.As(err, &userErr) || userErr == nil {
		return false
	}

	switch strings.TrimSpace(userErr.ProviderKey) {
	case consts.TryOnProviderKeyAliyunQwen:
		return shouldDisableAliyunQwenModelOnError(userErr)
	case consts.TryOnProviderKeyVolcengine:
		return shouldDisableVolcengineModelOnError(userErr)
	default:
		return false
	}
}

func shouldDisableAliyunQwenModelOnError(err *tryOnUserFacingError) bool {
	if err == nil {
		return false
	}

	code := strings.TrimSpace(err.Code)
	rawMessage := strings.TrimSpace(err.RawMessage)
	if _, ok := aliyunQwenDisableModelCodeAndMessages[aliyunQwenErrorLookupKey(code, rawMessage)]; ok {
		return true
	}
	if _, ok := aliyunQwenDisableModelMessages[rawMessage]; ok {
		return true
	}
	_, ok := aliyunQwenDisableModelCodes[code]
	return ok
}

func shouldDisableVolcengineModelOnError(err *tryOnUserFacingError) bool {
	if err == nil {
		return false
	}

	code := strings.TrimSpace(err.Code)
	rawMessage := strings.TrimSpace(err.RawMessage)
	if _, ok := volcengineDisableModelCodes[code]; ok {
		return true
	}
	for _, prefix := range volcengineDisableModelMessagePrefixesByCode[code] {
		if rawMessage == prefix || strings.HasPrefix(rawMessage, prefix) {
			return true
		}
	}
	return false
}

func getTryOnErrorProviderKey(err error) string {
	var userErr *tryOnUserFacingError
	if errors.As(err, &userErr) && userErr != nil {
		return strings.TrimSpace(userErr.ProviderKey)
	}
	return ""
}
