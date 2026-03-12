package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"github.com/volcengine/volcengine-go-sdk/volcengine"

	"server/internal/consts"
	"server/internal/logic/aitask"
	"server/internal/model/entity"
)

const defaultVolcengineBaseURL = "https://ark.cn-beijing.volces.com/api/v3"

type volcengineConnector struct{}

func init() {
	aitask.RegisterConnector(consts.TryOnProviderKeyVolcengine, &volcengineConnector{})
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

func (c *volcengineConnector) Generate(ctx context.Context, req *aitask.TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*aitask.TaskResult, error) {
	cfg := c.getGlobalConfig(provider)
	if cfg.APIKey == "" {
		return nil, gerror.New("Volcengine API Key 未配置")
	}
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

func (c *volcengineConnector) GetStatus(ctx context.Context, taskID string, provider *entity.AiProvider) (*aitask.TaskResult, error) {
	cfg := c.getGlobalConfig(provider)
	client := arkruntime.NewClientWithApiKey(cfg.APIKey, arkruntime.WithBaseUrl(cfg.BaseURL))

	resp, err := client.GetContentGenerationTask(ctx, arkmodel.GetContentGenerationTaskRequest{ID: taskID})
	if err != nil {
		return nil, gerror.Wrap(err, "获取火山任务状态失败")
	}

	result := &aitask.TaskResult{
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

// ── Try-On image generation ────────────────────────────────────────────────

func (c *volcengineConnector) generateTryOn(ctx context.Context, client *arkruntime.Client, req *aitask.TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*aitask.TaskResult, error) {
	mCfg := c.getModelConfig(modelItem)

	modelImageUrl, _ := req.ExtraParams["modelImageUrl"].(string)
	garmentImageUrl, _ := req.ExtraParams["garmentImageUrl"].(string)
	modelImageName, _ := req.ExtraParams["modelImageName"].(string)
	garmentImageName, _ := req.ExtraParams["garmentImageName"].(string)

	modelImagePath, err := aitask.ResolveUploadUrlToLocalPath(ctx, modelImageUrl)
	if err != nil {
		return nil, gerror.Wrap(err, "解析模特图路径失败")
	}
	garmentImagePath, err := aitask.ResolveUploadUrlToLocalPath(ctx, garmentImageUrl)
	if err != nil {
		return nil, gerror.Wrap(err, "解析服饰图路径失败")
	}

	modelImageDataURL, err := aitask.EncodeLocalImageAsDataURL(modelImagePath)
	if err != nil {
		return nil, gerror.Wrap(err, "编码模特图失败")
	}
	garmentImageDataURL, err := aitask.EncodeLocalImageAsDataURL(garmentImagePath)
	if err != nil {
		return nil, gerror.Wrap(err, "编码服饰图失败")
	}

	responseFormat, err := normalizeVolcengineResponseFormat(mCfg.ResponseFormat)
	if err != nil {
		return nil, err
	}

	configuredOutputFormat := strings.TrimSpace(mCfg.OutputFormat)
	saveOutputFormat := "png"

	generateReq := arkmodel.GenerateImagesRequest{
		Model:          modelItem.ModelKey,
		Prompt:         req.Prompt,
		Image:          []string{modelImageDataURL, garmentImageDataURL},
		ResponseFormat: volcengine.String(responseFormat),
		Watermark:      volcengine.Bool(mCfg.Watermark),
	}
	if mCfg.Size != "" {
		generateReq.Size = volcengine.String(mCfg.Size)
	}
	if configuredOutputFormat != "" {
		outputFormat, normalizedSaveFormat, err := normalizeVolcengineOutputFormat(configuredOutputFormat)
		if err != nil {
			return nil, err
		}
		generateReq.OutputFormat = outputFormat
		saveOutputFormat = normalizedSaveFormat
	}

	resp, err := client.GenerateImages(ctx, generateReq)
	if err != nil && generateReq.OutputFormat != nil && shouldRetryVolcengineWithoutOutputFormat(err) {
		generateReq.OutputFormat = nil
		resp, err = client.GenerateImages(ctx, generateReq)
	}
	if err != nil {
		volcErr := NewVolcengineError(req.TaskNo, provider.ProviderKey, gerror.Wrap(err, "调用 Volcengine GenerateImages 失败"), nil)
		logVolcengineGenerateFailure(ctx, req.TaskNo, provider, modelItem, volcErr)
		return nil, volcErr
	}
	if resp.Error != nil {
		volcErr := NewVolcengineError(req.TaskNo, provider.ProviderKey, nil, resp.Error)
		logVolcengineGenerateFailure(ctx, req.TaskNo, provider, modelItem, volcErr)
		return nil, volcErr
	}
	if len(resp.Data) == 0 || resp.Data[0] == nil {
		return nil, gerror.New("Volcengine 返回结果为空")
	}

	resultImage := resp.Data[0]
	var resultImageName string
	var resultImageUrl string
	if resultImage.B64Json != nil && strings.TrimSpace(*resultImage.B64Json) != "" {
		resultImageName, resultImageUrl, err = aitask.SaveGeneratedImageWithFormat(ctx, *resultImage.B64Json, req.TaskNo, saveOutputFormat)
	} else if resultImage.Url != nil && strings.TrimSpace(*resultImage.Url) != "" {
		resultImageName, resultImageUrl, err = aitask.SaveGeneratedImageFromURL(ctx, *resultImage.Url, req.TaskNo, saveOutputFormat)
	} else {
		return nil, gerror.New("Volcengine 未返回可用的结果图片")
	}
	if err != nil {
		return nil, err
	}

	resultSummary := fmt.Sprintf("服务商 %s / 模型 %s 已完成试衣生成（素材：%s + %s）。", provider.ProviderKey, modelItem.ModelKey, modelImageName, garmentImageName)
	return &aitask.TaskResult{ResultName: resultImageName, ResultURL: resultImageUrl, ResultSummary: resultSummary}, nil
}

// ── Video snapshot generation ──────────────────────────────────────────────

func (c *volcengineConnector) generateVideoShot(ctx context.Context, client *arkruntime.Client, req *aitask.TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*aitask.TaskResult, error) {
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

	return &aitask.TaskResult{
		TaskID:        resp.ID,
		ResultSummary: fmt.Sprintf("已提交视频任务至火山 (ID: %s)", resp.ID),
	}, nil
}

func (c *volcengineConnector) buildVideoPrompt(req *aitask.TaskRequest) string {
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

// ── Helpers ────────────────────────────────────────────────────────────────

func normalizeVolcengineResponseFormat(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", arkmodel.GenerateImagesResponseFormatBase64:
		return arkmodel.GenerateImagesResponseFormatBase64, nil
	case arkmodel.GenerateImagesResponseFormatURL:
		return arkmodel.GenerateImagesResponseFormatURL, nil
	default:
		return "", gerror.Newf("不支持的 Volcengine responseFormat: %s", value)
	}
}

func normalizeVolcengineOutputFormat(value string) (*arkmodel.OutputFormat, string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "png":
		format := arkmodel.OutputFormatPNG
		return &format, "png", nil
	case "jpg", "jpeg":
		format := arkmodel.OutputFormatJPEG
		return &format, "jpg", nil
	default:
		return nil, "", gerror.Newf("不支持的 Volcengine outputFormat: %s", value)
	}
}

func shouldRetryVolcengineWithoutOutputFormat(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "output_format") && strings.Contains(message, "not supported")
}

func logVolcengineGenerateFailure(ctx context.Context, taskNo string, provider *entity.AiProvider, modelItem *entity.AiModel, err error) {
	providerKey := ""
	modelKey := ""
	if provider != nil {
		providerKey = strings.TrimSpace(provider.ProviderKey)
	}
	if modelItem != nil {
		modelKey = strings.TrimSpace(modelItem.ModelKey)
	}

	var userErr *aitask.UserFacingError
	if gerror.As(err, &userErr) {
		g.Log().Errorf(ctx, "volcengine generate failed, taskNo=%s, providerKey=%s, modelKey=%s, code=%s, requestId=%s, message=%s, userMessage=%s, err=%v", taskNo, providerKey, modelKey, userErr.Code, userErr.RequestID, userErr.RawMessage, userErr.UserMessage, userErr.Cause)
		return
	}
	g.Log().Errorf(ctx, "volcengine generate failed, taskNo=%s, providerKey=%s, modelKey=%s, err=%v", taskNo, providerKey, modelKey, err)
}
