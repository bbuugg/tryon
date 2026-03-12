package tryon

import (
	"context"
	"server/internal/dto"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"server/internal/logic/aitask"
	"server/internal/model/entity"
)

type tryOnGenerateResult struct {
	ResultImageName string
	ResultImageUrl  string
	ResultSummary   string
}

func loadProviderCatalog(ctx context.Context) ([]*aitask.ProviderRuntime, error) {
	return aitask.LoadCatalog(ctx, aitask.CapabilityImageEdit)
}

func buildProviderCatalogOutput(catalog []*aitask.ProviderRuntime) *dto.TryOnProviderCatalogOutput {
	list := make([]*dto.TryOnProviderOptionOutput, 0, len(catalog))
	for _, provider := range catalog {
		models := make([]*dto.TryOnModelOptionOutput, 0, len(provider.Models))
		for _, modelItem := range provider.Models {
			label := strings.TrimSpace(modelItem.ModelName)
			if label == "" {
				label = modelItem.ModelKey
			}
			models = append(models, &dto.TryOnModelOptionOutput{
				ModelKey:    modelItem.ModelKey,
				Label:       label,
				Description: modelItem.Description,
			})
		}

		label := strings.TrimSpace(provider.Provider.ProviderName)
		if label == "" {
			label = provider.Provider.ProviderKey
		}

		list = append(list, &dto.TryOnProviderOptionOutput{
			ProviderKey: provider.Provider.ProviderKey,
			Label:       label,
			Description: provider.Provider.Description,
			Models:      models,
		})
	}

	return &dto.TryOnProviderCatalogOutput{List: list}
}

func normalizeCreateProviderSelection(ctx context.Context, providerKey string, modelKey string) (string, string, error) {
	return aitask.NormalizeProviderSelection(ctx, aitask.CapabilityImageEdit, providerKey, modelKey)
}

func resolveProviderModel(ctx context.Context, providerKey string, modelKey string) (*aitask.ProviderRuntime, *entity.AiModel, error) {
	return aitask.ResolveProviderModel(ctx, aitask.CapabilityImageEdit, providerKey, modelKey)
}

func getProviderRecordByID(ctx context.Context, providerID uint64) (*entity.AiProvider, error) {
	providers, err := aitask.LoadCatalogAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range providers {
		if p.Id == providerID {
			return p, nil
		}
	}
	return nil, nil
}

func validateProviderModelExists(ctx context.Context, providerKey string, modelKey string) error {
	_, _, err := resolveProviderModel(ctx, providerKey, modelKey)
	return err
}

func isValidEnableStatus(value int) bool {
	return value == 0 || value == 1
}

func isValidBinaryFlag(value int) bool {
	return value == 0 || value == 1
}

func normalizeConfigJSON(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || value == "{}" {
		return "", nil
	}
	return value, nil
}

func nullableJSONString(value string) interface{} {
	value = strings.TrimSpace(value)
	if value == "" || value == "{}" {
		return nil
	}
	return value
}

// resolveFailReason wraps aitask.ResolveFailReason for backward compat.
func resolveTryOnFailReason(err error) string {
	var userErr *aitask.UserFacingError
	if gerror.As(err, &userErr) && strings.TrimSpace(userErr.UserMessage) != "" {
		return strings.TrimSpace(userErr.UserMessage)
	}
	if err == nil {
		return ""
	}
	return strings.TrimSpace(err.Error())
}
