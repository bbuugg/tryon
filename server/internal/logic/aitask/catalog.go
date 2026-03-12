package aitask

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"server/internal/dao"
	"server/internal/model/entity"
)

// ProviderRuntime holds a resolved provider with its models and adapter.
type ProviderRuntime struct {
	Provider *entity.AiProvider
	Models   []*entity.AiModel
	Adapter  AiConnector
}

// LoadCatalog loads all active providers and their models filtered by capability.
func LoadCatalog(ctx context.Context, capability string) ([]*ProviderRuntime, error) {
	providerCols := dao.AiProvider.Columns()
	var providers []*entity.AiProvider
	err := dao.AiProvider.Ctx(ctx).
		Where(providerCols.Status, 1).
		Where(fmt.Sprintf("%s IS NULL", providerCols.DeletedAt)).
		OrderAsc(providerCols.Sort).
		OrderAsc(providerCols.Id).
		Scan(&providers)
	if err != nil {
		return nil, err
	}

	catalog := make([]*ProviderRuntime, 0, len(providers))
	providerById := make(map[uint64]*ProviderRuntime, len(providers))
	providerIds := make([]uint64, 0, len(providers))
	for _, provider := range providers {
		adapterKey := strings.TrimSpace(provider.AdapterKey)
		adapter := GetConnector(adapterKey)
		if adapter == nil {
			continue
		}

		item := &ProviderRuntime{
			Provider: provider,
			Models:   make([]*entity.AiModel, 0),
			Adapter:  adapter,
		}
		catalog = append(catalog, item)
		providerById[provider.Id] = item
		providerIds = append(providerIds, provider.Id)
	}
	if len(providerIds) == 0 {
		return []*ProviderRuntime{}, nil
	}

	modelCols := dao.AiModel.Columns()
	var models []*entity.AiModel
	err = dao.AiModel.Ctx(ctx).
		Where(fmt.Sprintf("%s IN (?)", modelCols.ProviderId), providerIds).
		Where(modelCols.Status, 1).
		Where(fmt.Sprintf("%s IS NULL", modelCols.DeletedAt)).
		OrderAsc(modelCols.Sort).
		OrderAsc(modelCols.Id).
		Scan(&models)
	if err != nil {
		return nil, err
	}

	for _, modelItem := range models {
		if !IsCapabilityMatch(modelItem, capability) {
			continue
		}
		provider := providerById[modelItem.ProviderId]
		if provider == nil {
			continue
		}
		provider.Models = append(provider.Models, modelItem)
	}

	filtered := make([]*ProviderRuntime, 0, len(catalog))
	for _, item := range catalog {
		if len(item.Models) == 0 {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered, nil
}

// LoadCatalogAll loads all active providers and their models WITHOUT adapter check.
// This is used for admin/manage pages where we want to show all providers.
func LoadCatalogAll(ctx context.Context) ([]*entity.AiProvider, error) {
	providerCols := dao.AiProvider.Columns()
	var providers []*entity.AiProvider
	err := dao.AiProvider.Ctx(ctx).
		Where(fmt.Sprintf("%s IS NULL", providerCols.DeletedAt)).
		OrderAsc(providerCols.Sort).
		OrderAsc(providerCols.Id).
		Scan(&providers)
	if err != nil {
		return nil, err
	}
	return providers, nil
}

// FindProvider finds a provider runtime by key in a catalog.
func FindProvider(catalog []*ProviderRuntime, providerKey string) *ProviderRuntime {
	providerKey = strings.TrimSpace(providerKey)
	for _, provider := range catalog {
		if provider.Provider.ProviderKey == providerKey {
			return provider
		}
	}
	return nil
}

// FindModel finds a model by key in a provider runtime.
func FindModel(provider *ProviderRuntime, modelKey string) *entity.AiModel {
	modelKey = strings.TrimSpace(modelKey)
	for _, item := range provider.Models {
		if item.ModelKey == modelKey {
			return item
		}
	}
	return nil
}

// GetDefaultProviderModel returns the first provider key and its default model key.
func GetDefaultProviderModel(catalog []*ProviderRuntime) (string, string) {
	for _, item := range catalog {
		modelKey := GetDefaultModelKey(item)
		if modelKey == "" {
			continue
		}
		return item.Provider.ProviderKey, modelKey
	}
	return "", ""
}

// GetDefaultModelKey returns the default model key for a provider,
// or the first model key if no default is set.
func GetDefaultModelKey(provider *ProviderRuntime) string {
	for _, item := range provider.Models {
		if item.IsDefault > 0 {
			return item.ModelKey
		}
	}
	if len(provider.Models) == 0 {
		return ""
	}
	return provider.Models[0].ModelKey
}

// NormalizeProviderSelection normalizes the user's provider/model selection,
// filling in defaults if needed.
func NormalizeProviderSelection(ctx context.Context, capability string, providerKey string, modelKey string) (string, string, error) {
	providerKey = strings.TrimSpace(providerKey)
	modelKey = strings.TrimSpace(modelKey)
	catalog, err := LoadCatalog(ctx, capability)
	if err != nil {
		return "", "", err
	}
	defaultProviderKey, defaultModelKey := GetDefaultProviderModel(catalog)

	if providerKey == "" {
		providerKey = defaultProviderKey
	}
	if providerKey == "" {
		return "", "", gerror.New("当前没有可用的AI服务商")
	}

	provider := FindProvider(catalog, providerKey)
	if provider == nil {
		return "", "", gerror.Newf("不支持的AI服务商: %s", providerKey)
	}

	if modelKey == "" {
		if provider.Provider.ProviderKey == defaultProviderKey {
			modelKey = defaultModelKey
		}
		if modelKey == "" {
			modelKey = GetDefaultModelKey(provider)
		}
	}
	if modelKey == "" {
		return "", "", gerror.Newf("服务商 %s 当前没有可用模型", providerKey)
	}

	return providerKey, modelKey, nil
}

// ResolveProviderModel resolves a provider and model from the catalog.
func ResolveProviderModel(ctx context.Context, capability string, providerKey string, modelKey string) (*ProviderRuntime, *entity.AiModel, error) {
	providerKey = strings.TrimSpace(providerKey)
	modelKey = strings.TrimSpace(modelKey)

	// If both are empty, pick defaults
	if providerKey == "" && modelKey == "" {
		catalog, err := LoadCatalog(ctx, capability)
		if err != nil {
			return nil, nil, err
		}
		if len(catalog) == 0 {
			return nil, nil, gerror.New("当前没有可用的AI服务商")
		}
		provider := catalog[0]
		var modelItem *entity.AiModel
		for _, m := range provider.Models {
			if m.IsDefault > 0 {
				modelItem = m
				break
			}
		}
		if modelItem == nil && len(provider.Models) > 0 {
			modelItem = provider.Models[0]
		}
		if modelItem == nil {
			return nil, nil, gerror.New("当前没有可用的AI模型")
		}
		return provider, modelItem, nil
	}

	if providerKey == "" {
		return nil, nil, gerror.New("任务未记录AI服务商")
	}
	if modelKey == "" {
		return nil, nil, gerror.New("任务未记录AI模型")
	}
	catalog, err := LoadCatalog(ctx, capability)
	if err != nil {
		return nil, nil, err
	}
	if len(catalog) == 0 {
		return nil, nil, gerror.New("当前没有可用的AI服务商")
	}

	provider := FindProvider(catalog, providerKey)
	if provider == nil {
		return nil, nil, gerror.Newf("不支持的AI服务商: %s", providerKey)
	}

	modelItem := FindModel(provider, modelKey)
	if modelItem == nil {
		return nil, nil, gerror.Newf("服务商 %s 不支持模型 %s", providerKey, modelKey)
	}

	return provider, modelItem, nil
}
