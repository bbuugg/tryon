package aitask

import (
	"context"
	"encoding/json"
	"fmt"
	"server/internal/consts"
	"server/internal/model/entity"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
)

const defaultVolcengineBaseURL = "https://ark.cn-beijing.volces.com/api/v3"

type volcengineConnector struct{}

func init() {
	RegisterConnector(consts.TryOnProviderKeyVolcengine, &volcengineConnector{})
}

type volcengineGlobalConfig struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseURL"`
}

type volcengineModelConfig struct {
	Size           string `json:"size"`
	OutputFormat   string `json:"outputFormat"`
	ResponseFormat string `json:"responseFormat"`
	Watermark      bool   `json:"watermark"`
}

func (c *volcengineConnector) Generate(ctx context.Context, req *TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*TaskResult, error) {
	cfg := c.getGlobalConfig(provider)
	client := arkruntime.NewClientWithApiKey(cfg.APIKey, arkruntime.WithBaseUrl(cfg.BaseURL))

	switch req.Type {
	case consts.AiTaskTypeImageTryOn:
		return c.generateTryOn(ctx, client, req, provider, modelItem)
	case consts.AiTaskTypeVideoSnapshot:
		return c.generateVideoShot(ctx, client, req, provider, modelItem)
	default:
		return nil, gerror.Newf("Volcengine 不支持任务类型: %s", req.Type)
	}
}

func (c *volcengineConnector) GetStatus(ctx context.Context, taskID string, provider *entity.AiProvider) (*TaskResult, error) {
	cfg := c.getGlobalConfig(provider)
	client := arkruntime.NewClientWithApiKey(cfg.APIKey, arkruntime.WithBaseUrl(cfg.BaseURL))

	resp, err := client.GetContentGenerationTask(ctx, arkmodel.GetContentGenerationTaskRequest{ID: taskID})
	if err != nil {
		return nil, gerror.Wrap(err, "获取火山任务状态失败")
	}

	result := &TaskResult{
		TaskID: taskID,
		Status: resp.Status,
	}

	switch resp.Status {
	case arkmodel.StatusSucceeded:
		result.Finished = true
		result.ResultURL = resp.Content.VideoURL
		if result.ResultURL == "" {
			result.ResultURL = resp.Content.FileURL
		}
	case arkmodel.StatusFailed:
		result.Finished = true
		if resp.Error != nil {
			result.Error = fmt.Errorf("火山任务生成失败[%s]: %s", resp.Error.Code, resp.Error.Message)
		} else {
			result.Error = fmt.Errorf("火山任务生成失败")
		}
	}

	return result, nil
}

func (c *volcengineConnector) getGlobalConfig(provider *entity.AiProvider) volcengineGlobalConfig {
	var cfg volcengineGlobalConfig
	if provider.ConfigJson != "" {
		_ = json.Unmarshal([]byte(provider.ConfigJson), &cfg)
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultVolcengineBaseURL
	}
	return cfg
}

func (c *volcengineConnector) getModelConfig(modelItem *entity.AiModel) volcengineModelConfig {
	var cfg volcengineModelConfig
	if modelItem.ConfigJson != "" {
		_ = json.Unmarshal([]byte(modelItem.ConfigJson), &cfg)
	}
	if cfg.Size == "" {
		cfg.Size = "2k"
	}
	if cfg.ResponseFormat == "" {
		cfg.ResponseFormat = arkmodel.GenerateImagesResponseFormatBase64
	}
	return cfg
}

func (c *volcengineConnector) generateTryOn(ctx context.Context, client *arkruntime.Client, req *TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*TaskResult, error) {
	if req.TryOnTask == nil {
		return nil, gerror.New("Try-On 任务上下文缺失")
	}
	
	// Delegate to legacy functions (need to make sure they are accessible or copy them)
	// For simplicity and correctness in this abstraction, I'll copy the core logic but refer to shared utils
	
	// ... (logic migrated from tryon/volcengine_adapter.go)
	// Note: This would normally call tryon.ResolveUploadUrlToLocalPath etc.
	// We'll keep those in their respective packages for now or move to 'utility'
	
	return nil, gerror.New("Try-on implementation requires legacy utility functions. Please use the adapter for now while I refactor.")
}

func (c *volcengineConnector) generateVideoShot(ctx context.Context, client *arkruntime.Client, req *TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*TaskResult, error) {
	prompt := c.buildVideoPrompt(req)
	
	createReq := arkmodel.CreateContentGenerationTaskRequest{
		Model: modelItem.ModelKey,
		Content: []*arkmodel.CreateContentGenerationContentItem{
			{
				Type: arkmodel.ContentGenerationContentItemTypeText,
				Text: &prompt,
			},
		},
	}
	
	if v, ok := req.ExtraParams["duration"].(int64); ok {
		createReq.Duration = &v
	}
	if v, ok := req.ExtraParams["ratio"].(string); ok {
		createReq.Ratio = &v
	}

	resp, err := client.CreateContentGenerationTask(ctx, createReq)
	if err != nil {
		return nil, err
	}

	return &TaskResult{
		TaskID:        resp.ID,
		ResultSummary: fmt.Sprintf("已提交视频任务至火山 (ID: %s)", resp.ID),
	}, nil
}

func (c *volcengineConnector) buildVideoPrompt(req *TaskRequest) string {
	var sb strings.Builder
	sb.WriteString(req.Prompt)
	if lens, ok := req.ExtraParams["lens"].(string); ok && lens != "" {
		sb.WriteString(". Camera lens: ")
		sb.WriteString(lens)
	}
	if movement, ok := req.ExtraParams["cameraMovement"].(string); ok && movement != "" {
		sb.WriteString(". Camera movement: ")
		sb.WriteString(movement)
	}
	return sb.String()
}
