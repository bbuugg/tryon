package video

import (
	"context"
	"fmt"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/dto"
	"server/internal/model/entity"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
)

type videoGenerateResult struct {
	VideoUrl      string
	ResultSummary string
	TaskID        string // For async polling
}

type videoProviderAdapter interface {
	Generate(ctx context.Context, in dto.VideoSnapshotCreateInput, provider *entity.AiProvider, modelItem *entity.AiModel) (*videoGenerateResult, error)
	GetTaskStatus(ctx context.Context, taskId string, provider *entity.AiProvider) (*videoGenerateResult, error)
}

var videoProviderAdapters = map[string]videoProviderAdapter{
	consts.TryOnProviderKeyVolcengine: &volcengineVideoAdapter{},
}

func loadVideoProviderCatalog(ctx context.Context) ([]*videoProviderRuntime, error) {
	providerCols := dao.AiProvider.Columns()
	var providers []*entity.AiProvider
	err := dao.AiProvider.Ctx(ctx).
		Where(providerCols.Status, 1).
		Where(fmt.Sprintf("%s IS NULL", providerCols.DeletedAt)).
		OrderAsc(providerCols.Sort).
		Scan(&providers)
	if err != nil {
		return nil, err
	}

	catalog := make([]*videoProviderRuntime, 0, len(providers))
	for _, provider := range providers {
		adapter := videoProviderAdapters[strings.TrimSpace(provider.AdapterKey)]
		if adapter == nil {
			continue
		}

		item := &videoProviderRuntime{
			Provider: provider,
			Models:   make([]*entity.AiModel, 0),
			Adapter:  adapter,
		}
		
		modelCols := dao.AiModel.Columns()
		var models []*entity.AiModel
		err = dao.AiModel.Ctx(ctx).
			Where(modelCols.ProviderId, provider.Id).
			Where(modelCols.Status, 1).
			Where(modelCols.Capability, "video-generate").
			Where(fmt.Sprintf("%s IS NULL", modelCols.DeletedAt)).
			OrderAsc(modelCols.Sort).
			Scan(&models)
		if err != nil {
			return nil, err
		}
		
		if len(models) == 0 {
			continue
		}
		
		item.Models = models
		catalog = append(catalog, item)
	}
	return catalog, nil
}

type videoProviderRuntime struct {
	Provider *entity.AiProvider
	Models   []*entity.AiModel
	Adapter  videoProviderAdapter
}

func resolveVideoProvider(ctx context.Context) (*videoProviderRuntime, *entity.AiModel, error) {
	catalog, err := loadVideoProviderCatalog(ctx)
	if err != nil {
		return nil, nil, err
	}
	if len(catalog) == 0 {
		return nil, nil, gerror.New("没有可用的视频执行服务商")
	}

	// Pick default or first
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
		return nil, nil, gerror.New("没有可用的视频生成模型")
	}

	return provider, modelItem, nil
}
