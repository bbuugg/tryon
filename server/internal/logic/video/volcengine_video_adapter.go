package video

import (
	"context"
	"encoding/json"
	"fmt"
	"server/internal/dto"
	"server/internal/model/entity"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
)

const defaultVolcengineVideoBaseURL = "https://ark.cn-beijing.volces.com/api/v3"

type volcengineVideoAdapter struct{}

type volcengineVideoProviderConfig struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseURL"`
}

type volcengineVideoModelConfig struct {
	FPS      int64  `json:"fps"`
	Duration int64  `json:"duration"`
	Ratio    string `json:"ratio"`
}

func (a *volcengineVideoAdapter) Generate(ctx context.Context, in dto.VideoSnapshotCreateInput, provider *entity.AiProvider, modelItem *entity.AiModel) (*videoGenerateResult, error) {
	var pCfg volcengineVideoProviderConfig
	if provider.ConfigJson != "" {
		if err := json.Unmarshal([]byte(provider.ConfigJson), &pCfg); err != nil {
			return nil, gerror.Wrap(err, "解析火山服务商配置失败")
		}
	}
	if pCfg.BaseURL == "" {
		pCfg.BaseURL = defaultVolcengineVideoBaseURL
	}
	if pCfg.APIKey == "" {
		return nil, gerror.New("Volcengine API Key 未配置")
	}

	var mCfg volcengineVideoModelConfig
	if modelItem.ConfigJson != "" {
		if err := json.Unmarshal([]byte(modelItem.ConfigJson), &mCfg); err != nil {
			return nil, gerror.Wrap(err, "解析火山模型配置失败")
		}
	}

	client := arkruntime.NewClientWithApiKey(pCfg.APIKey, arkruntime.WithBaseUrl(pCfg.BaseURL))
	
	prompt := buildVideoPrompt(in)
	
	req := arkmodel.CreateContentGenerationTaskRequest{
		Model: modelItem.ModelKey,
		Content: []*arkmodel.CreateContentGenerationContentItem{
			{
				Type: arkmodel.ContentGenerationContentItemTypeText,
				Text: &prompt,
			},
		},
	}
	
	if mCfg.Duration > 0 {
		req.Duration = &mCfg.Duration
	}
	if mCfg.Ratio != "" {
		req.Ratio = &mCfg.Ratio
	}

	resp, err := client.CreateContentGenerationTask(ctx, req)
	if err != nil {
		return nil, newVolcengineVideoError(in.ShotId, provider.ProviderKey, err, nil)
	}

	return &videoGenerateResult{
		TaskID:        resp.ID,
		ResultSummary: fmt.Sprintf("已提交视频生成任务至 Volcengine (TaskID: %s)", resp.ID),
	}, nil
}

func (a *volcengineVideoAdapter) GetTaskStatus(ctx context.Context, taskId string, provider *entity.AiProvider) (*videoGenerateResult, error) {
	var pCfg volcengineVideoProviderConfig
	if provider.ConfigJson != "" {
		if err := json.Unmarshal([]byte(provider.ConfigJson), &pCfg); err != nil {
			return nil, gerror.Wrap(err, "解析火山服务商配置失败")
		}
	}
	if pCfg.BaseURL == "" {
		pCfg.BaseURL = defaultVolcengineVideoBaseURL
	}

	client := arkruntime.NewClientWithApiKey(pCfg.APIKey, arkruntime.WithBaseUrl(pCfg.BaseURL))
	
	resp, err := client.GetContentGenerationTask(ctx, arkmodel.GetContentGenerationTaskRequest{
		ID: taskId,
	})
	if err != nil {
		return nil, newVolcengineVideoError("", provider.ProviderKey, err, nil)
	}

	switch resp.Status {
	case arkmodel.StatusSucceeded:
		return &videoGenerateResult{
			VideoUrl:      resp.Content.VideoURL,
			ResultSummary: "视频生成成功",
			TaskID:        resp.ID,
		}, nil
	case arkmodel.StatusFailed:
		return nil, newVolcengineVideoError(taskId, provider.ProviderKey, fmt.Errorf("视频生成任务失败: %s", resp.Status), resp.Error)
	default:
		// Still running
		return &videoGenerateResult{
			TaskID:        resp.ID,
			ResultSummary: fmt.Sprintf("任务状态: %s", resp.Status),
		}, nil
	}
}

func buildVideoPrompt(in dto.VideoSnapshotCreateInput) string {
	var sb strings.Builder
	sb.WriteString(in.Prompt)
	if in.Lens != "" {
		sb.WriteString(". Camera lens: ")
		sb.WriteString(in.Lens)
	}
	if in.CameraMovement != "" {
		sb.WriteString(". Camera movement: ")
		sb.WriteString(in.CameraMovement)
	}
	return sb.String()
}
