package tryon

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"server/internal/consts"
	"server/internal/model"
	"server/internal/model/entity"
)

type tryOnGenerateResult struct {
	ResultImageName string
	ResultImageUrl  string
	ResultSummary   string
}

type tryOnProviderAdapter interface {
	Generate(ctx context.Context, task *entity.AiTryOnTask, modelItem *tryOnModelRegistration) (*tryOnGenerateResult, error)
}

type tryOnProviderRegistration struct {
	ProviderKey string
	Label       string
	Description string
	Models      []*tryOnModelRegistration
	Adapter     tryOnProviderAdapter
}

type tryOnModelRegistration struct {
	ModelKey    string
	Label       string
	Description string
}

var tryOnProviderRegistry = []*tryOnProviderRegistration{
	{
		ProviderKey: consts.TryOnProviderKeyOpenAI,
		Label:       "OpenAI",
		Description: "通用 AI 图像生成/编辑服务商接入层，当前先提供可扩展占位实现。",
		Models: []*tryOnModelRegistration{
			{
				ModelKey:    consts.TryOnModelKeyV3,
				Label:       "V3",
				Description: "首个内置模型接入点，当前走本地占位生成链路，后续可替换为真实 OpenAI 能力。",
			},
		},
		Adapter: &openAITryOnAdapter{},
	},
}

type openAITryOnAdapter struct{}

func (a *openAITryOnAdapter) Generate(ctx context.Context, task *entity.AiTryOnTask, modelItem *tryOnModelRegistration) (*tryOnGenerateResult, error) {
	time.Sleep(2 * time.Second)

	resultImageUrl := task.ModelImageUrl
	resultImageName := buildResultImageName(task.ModelImageName)
	resultSummary := fmt.Sprintf(
		"服务商 %s / 模型 %s 已完成试衣流程：已基于素材 %s 和 %s 完成 MVP 占位生成。当前结果图先复用已上传素材占位，后续可在 provider adapter 中接入真实 AI 模型输出。",
		task.ProviderKey,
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

func buildProviderCatalogOutput() *model.TryOnProviderCatalogOutput {
	list := make([]*model.TryOnProviderOptionOutput, 0, len(tryOnProviderRegistry))
	for _, provider := range tryOnProviderRegistry {
		models := make([]*model.TryOnModelOptionOutput, 0, len(provider.Models))
		for _, modelItem := range provider.Models {
			models = append(models, &model.TryOnModelOptionOutput{
				ModelKey:    modelItem.ModelKey,
				Label:       modelItem.Label,
				Description: modelItem.Description,
			})
		}

		list = append(list, &model.TryOnProviderOptionOutput{
			ProviderKey: provider.ProviderKey,
			Label:       provider.Label,
			Description: provider.Description,
			Models:      models,
		})
	}

	return &model.TryOnProviderCatalogOutput{List: list}
}

func normalizeProviderSelection(providerKey string, modelKey string) (string, string) {
	providerKey = strings.TrimSpace(providerKey)
	modelKey = strings.TrimSpace(modelKey)
	defaultProviderKey, defaultModelKey := getDefaultProviderModel()

	if providerKey == "" {
		providerKey = defaultProviderKey
	}

	provider := getTryOnProviderRegistration(providerKey)
	if provider == nil {
		return providerKey, modelKey
	}

	if modelKey == "" {
		if provider.ProviderKey == defaultProviderKey {
			modelKey = defaultModelKey
		}
		if modelKey == "" && len(provider.Models) > 0 {
			modelKey = provider.Models[0].ModelKey
		}
	}

	return providerKey, modelKey
}

func resolveProviderModel(providerKey string, modelKey string) (*tryOnProviderRegistration, *tryOnModelRegistration, error) {
	providerKey = strings.TrimSpace(providerKey)
	modelKey = strings.TrimSpace(modelKey)

	provider := getTryOnProviderRegistration(providerKey)
	if provider == nil {
		return nil, nil, gerror.Newf("不支持的AI服务商: %s", providerKey)
	}

	modelItem := provider.getModel(modelKey)
	if modelItem == nil {
		return nil, nil, gerror.Newf("服务商 %s 不支持模型 %s", providerKey, modelKey)
	}

	return provider, modelItem, nil
}

func getDefaultProviderModel() (string, string) {
	return consts.TryOnProviderKeyOpenAI, consts.TryOnModelKeyV3
}

func getTryOnProviderRegistration(providerKey string) *tryOnProviderRegistration {
	for _, provider := range tryOnProviderRegistry {
		if provider.ProviderKey == providerKey {
			return provider
		}
	}
	return nil
}

func (r *tryOnProviderRegistration) getModel(modelKey string) *tryOnModelRegistration {
	for _, item := range r.Models {
		if item.ModelKey == modelKey {
			return item
		}
	}
	return nil
}
