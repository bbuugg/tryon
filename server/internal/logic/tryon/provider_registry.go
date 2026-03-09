package tryon

import (
	"context"
	"fmt"
	"server/internal/dto"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
)

type tryOnGenerateResult struct {
	ResultImageName string
	ResultImageUrl  string
	ResultSummary   string
}

type tryOnProviderAdapter interface {
	Generate(ctx context.Context, task *entity.AiTryOnTask, provider *entity.AiProvider, modelItem *entity.AiModel) (*tryOnGenerateResult, error)
}

type tryOnProviderRuntime struct {
	Provider *entity.AiProvider
	Models   []*entity.AiModel
	Adapter  tryOnProviderAdapter
}

var tryOnProviderAdapters = map[string]tryOnProviderAdapter{
	consts.TryOnProviderKeyOpenAI:     &openAITryOnAdapter{},
	consts.TryOnProviderKeyVolcengine: &volcengineTryOnAdapter{},
	consts.TryOnProviderKeyGemini:     &geminiTryOnAdapter{},
	consts.TryOnProviderKeyAliyunQwen: &aliyunQwenTryOnAdapter{},
}

type openAITryOnAdapter struct{}

func loadProviderCatalog(ctx context.Context) ([]*tryOnProviderRuntime, error) {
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

	catalog := make([]*tryOnProviderRuntime, 0, len(providers))
	providerById := make(map[uint64]*tryOnProviderRuntime, len(providers))
	providerIds := make([]uint64, 0, len(providers))
	for _, provider := range providers {
		adapter := getTryOnProviderAdapter(resolveTryOnProviderAdapterKey(provider))
		if adapter == nil {
			continue
		}

		item := &tryOnProviderRuntime{
			Provider: provider,
			Models:   make([]*entity.AiModel, 0),
			Adapter:  adapter,
		}
		catalog = append(catalog, item)
		providerById[provider.Id] = item
		providerIds = append(providerIds, provider.Id)
	}
	if len(providerIds) == 0 {
		return []*tryOnProviderRuntime{}, nil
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
		if !isTryOnModelSupported(modelItem) {
			continue
		}
		provider := providerById[modelItem.ProviderId]
		if provider == nil {
			continue
		}
		provider.Models = append(provider.Models, modelItem)
	}

	filtered := make([]*tryOnProviderRuntime, 0, len(catalog))
	for _, item := range catalog {
		if len(item.Models) == 0 {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered, nil
}

func buildProviderCatalogOutput(catalog []*tryOnProviderRuntime) *dto.TryOnProviderCatalogOutput {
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
	providerKey = strings.TrimSpace(providerKey)
	modelKey = strings.TrimSpace(modelKey)
	catalog, err := loadProviderCatalog(ctx)
	if err != nil {
		return "", "", err
	}
	defaultProviderKey, defaultModelKey := getDefaultProviderModel(catalog)

	if providerKey == "" {
		providerKey = defaultProviderKey
	}
	if providerKey == "" {
		return "", "", gerror.New("当前没有可用的AI服务商")
	}

	provider := findProviderRuntime(catalog, providerKey)
	if provider == nil {
		return "", "", gerror.Newf("不支持的AI服务商: %s", providerKey)
	}

	if modelKey == "" {
		if provider.Provider.ProviderKey == defaultProviderKey {
			modelKey = defaultModelKey
		}
		if modelKey == "" {
			modelKey = getDefaultModelKey(provider)
		}
	}
	if modelKey == "" {
		return "", "", gerror.Newf("服务商 %s 当前没有可用模型", providerKey)
	}

	return providerKey, modelKey, nil
}

func resolveProviderModel(ctx context.Context, providerKey string, modelKey string) (*tryOnProviderRuntime, *entity.AiModel, error) {
	providerKey = strings.TrimSpace(providerKey)
	modelKey = strings.TrimSpace(modelKey)
	if providerKey == "" {
		return nil, nil, gerror.New("任务未记录AI服务商")
	}
	if modelKey == "" {
		return nil, nil, gerror.New("任务未记录AI模型")
	}
	catalog, err := loadProviderCatalog(ctx)
	if err != nil {
		return nil, nil, err
	}
	if len(catalog) == 0 {
		return nil, nil, gerror.New("当前没有可用的AI服务商")
	}

	provider := findProviderRuntime(catalog, providerKey)
	if provider == nil {
		return nil, nil, gerror.Newf("不支持的AI服务商: %s", providerKey)
	}

	modelItem := findProviderModel(provider, modelKey)
	if modelItem == nil {
		return nil, nil, gerror.Newf("服务商 %s 不支持模型 %s", providerKey, modelKey)
	}

	return provider, modelItem, nil
}

func getDefaultProviderModel(catalog []*tryOnProviderRuntime) (string, string) {
	for _, item := range catalog {
		modelKey := getDefaultModelKey(item)
		if modelKey == "" {
			continue
		}
		return item.Provider.ProviderKey, modelKey
	}
	return "", ""
}

func getDefaultModelKey(provider *tryOnProviderRuntime) string {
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

func getTryOnProviderAdapter(providerKey string) tryOnProviderAdapter {
	return tryOnProviderAdapters[strings.TrimSpace(providerKey)]
}

func resolveTryOnProviderAdapterKey(provider *entity.AiProvider) string {
	if provider == nil {
		return ""
	}
	return strings.TrimSpace(provider.AdapterKey)
}

func findProviderRuntime(catalog []*tryOnProviderRuntime, providerKey string) *tryOnProviderRuntime {
	providerKey = strings.TrimSpace(providerKey)
	for _, provider := range catalog {
		if provider.Provider.ProviderKey == providerKey {
			return provider
		}
	}
	return nil
}

func findProviderModel(provider *tryOnProviderRuntime, modelKey string) *entity.AiModel {
	modelKey = strings.TrimSpace(modelKey)
	for _, item := range provider.Models {
		if item.ModelKey == modelKey {
			return item
		}
	}
	return nil
}

func isTryOnModelSupported(modelItem *entity.AiModel) bool {
	capability := strings.ToLower(strings.TrimSpace(modelItem.Capability))
	return capability == "" || capability == "image-edit" || capability == "image-generate"
}
