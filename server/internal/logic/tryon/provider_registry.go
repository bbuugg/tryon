package tryon

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model"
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
	consts.TryOnProviderKeyOpenAI: &openAITryOnAdapter{},
}

type openAITryOnAdapter struct{}

func (a *openAITryOnAdapter) Generate(ctx context.Context, task *entity.AiTryOnTask, provider *entity.AiProvider, modelItem *entity.AiModel) (*tryOnGenerateResult, error) {
	time.Sleep(2 * time.Second)

	resultImageUrl := task.ModelImageUrl
	resultImageName := buildResultImageName(task.ModelImageName)
	resultSummary := fmt.Sprintf(
		"服务商 %s / 模型 %s 已完成试衣流程：已基于素材 %s 和 %s 完成 MVP 占位生成。当前结果图先复用已上传素材占位，后续可在 provider adapter 中接入真实 AI 模型输出。",
		provider.ProviderKey,
		modelItem.ModelKey,
		task.ModelImageName,
		task.GarmentImageName,
	)

	return &tryOnGenerateResult{
		ResultImageName: resultImageName,
		ResultImageUrl:  resultImageUrl,
		ResultSummary:   resultSummary,
	}, nil
}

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
		adapter := getTryOnProviderAdapter(provider.ProviderKey)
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

func buildProviderCatalogOutput(catalog []*tryOnProviderRuntime) *model.TryOnProviderCatalogOutput {
	list := make([]*model.TryOnProviderOptionOutput, 0, len(catalog))
	for _, provider := range catalog {
		models := make([]*model.TryOnModelOptionOutput, 0, len(provider.Models))
		for _, modelItem := range provider.Models {
			label := strings.TrimSpace(modelItem.ModelName)
			if label == "" {
				label = modelItem.ModelKey
			}
			models = append(models, &model.TryOnModelOptionOutput{
				ModelKey:    modelItem.ModelKey,
				Label:       label,
				Description: modelItem.Description,
			})
		}

		label := strings.TrimSpace(provider.Provider.ProviderName)
		if label == "" {
			label = provider.Provider.ProviderKey
		}

		list = append(list, &model.TryOnProviderOptionOutput{
			ProviderKey: provider.Provider.ProviderKey,
			Label:       label,
			Description: provider.Provider.Description,
			Models:      models,
		})
	}

	return &model.TryOnProviderCatalogOutput{List: list}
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
		return providerKey, modelKey, nil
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

func normalizeStoredProviderSelection(providerKey string, modelKey string) (string, string) {
	providerKey = strings.TrimSpace(providerKey)
	modelKey = strings.TrimSpace(modelKey)
	if providerKey == "" {
		providerKey = consts.TryOnProviderKeyOpenAI
	}
	if modelKey == "" {
		modelKey = consts.TryOnModelKeyV3
	}
	return providerKey, modelKey
}

func resolveProviderModel(ctx context.Context, providerKey string, modelKey string) (*tryOnProviderRuntime, *entity.AiModel, error) {
	providerKey, modelKey = normalizeStoredProviderSelection(providerKey, modelKey)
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
	provider := findProviderRuntime(catalog, consts.TryOnProviderKeyOpenAI)
	if provider != nil {
		modelItem := findProviderModel(provider, consts.TryOnModelKeyV3)
		if modelItem != nil {
			return provider.Provider.ProviderKey, modelItem.ModelKey
		}
	}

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
	modelItem := findProviderModel(provider, consts.TryOnModelKeyV3)
	if modelItem != nil {
		return modelItem.ModelKey
	}
	if len(provider.Models) == 0 {
		return ""
	}
	return provider.Models[0].ModelKey
}

func getTryOnProviderAdapter(providerKey string) tryOnProviderAdapter {
	return tryOnProviderAdapters[strings.TrimSpace(providerKey)]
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
	return capability == "" || capability == "image-edit"
}
