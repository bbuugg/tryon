package tryon

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"github.com/volcengine/volcengine-go-sdk/volcengine"

	"server/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
)

const defaultVolcengineBaseURL = "https://ark.cn-beijing.volces.com/api/v3"

type volcengineTryOnAdapter struct{}

type volcengineProviderConfig struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseURL"`
}

type volcengineModelConfig struct {
	Size           string `json:"size"`
	OutputFormat   string `json:"outputFormat"`
	ResponseFormat string `json:"responseFormat"`
	Watermark      bool   `json:"watermark"`
}

func (a *volcengineTryOnAdapter) Generate(ctx context.Context, task *entity.AiTryOnTask, provider *entity.AiProvider, modelItem *entity.AiModel) (*tryOnGenerateResult, error) {
	var pCfg volcengineProviderConfig
	if provider.ConfigJson != "" {
		if err := json.Unmarshal([]byte(provider.ConfigJson), &pCfg); err != nil {
			return nil, gerror.Wrap(err, "解析火山服务商配置失败")
		}
	}
	if pCfg.BaseURL == "" {
		pCfg.BaseURL = defaultVolcengineBaseURL
	}
	if pCfg.APIKey == "" {
		return nil, gerror.New("Volcengine API Key 未配置")
	}

	var mCfg volcengineModelConfig
	if modelItem.ConfigJson != "" {
		if err := json.Unmarshal([]byte(modelItem.ConfigJson), &mCfg); err != nil {
			return nil, gerror.Wrap(err, "解析火山模型配置失败")
		}
	}

	if mCfg.Size == "" {
		mCfg.Size = "2k"
	}
	if mCfg.ResponseFormat == "" {
		mCfg.ResponseFormat = arkmodel.GenerateImagesResponseFormatBase64
	}

	modelImagePath, err := resolveUploadUrlToLocalPath(ctx, task.ModelImageUrl)
	if err != nil {
		return nil, gerror.Wrap(err, "解析模特图路径失败")
	}
	garmentImagePath, err := resolveUploadUrlToLocalPath(ctx, task.GarmentImageUrl)
	if err != nil {
		return nil, gerror.Wrap(err, "解析服饰图路径失败")
	}

	modelImageDataURL, err := encodeLocalImageAsDataURL(modelImagePath)
	if err != nil {
		return nil, gerror.Wrap(err, "编码模特图失败")
	}
	garmentImageDataURL, err := encodeLocalImageAsDataURL(garmentImagePath)
	if err != nil {
		return nil, gerror.Wrap(err, "编码服饰图失败")
	}

	responseFormat, err := normalizeVolcengineResponseFormat(mCfg.ResponseFormat)
	if err != nil {
		return nil, err
	}

	configuredOutputFormat := strings.TrimSpace(mCfg.OutputFormat)
	saveOutputFormat := "png"

	client := arkruntime.NewClientWithApiKey(pCfg.APIKey, arkruntime.WithBaseUrl(pCfg.BaseURL))
	generateReq := arkmodel.GenerateImagesRequest{
		Model:          modelItem.ModelKey,
		Prompt:         buildTryOnPrompt(task),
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
		volcErr := newVolcengineTryOnError(task.TaskNo, provider.ProviderKey, gerror.Wrap(err, "调用 Volcengine GenerateImages 失败"), nil)
		logVolcengineGenerateFailure(ctx, task, provider, modelItem, volcErr)
		return nil, volcErr
	}
	if resp.Error != nil {
		volcErr := newVolcengineTryOnError(task.TaskNo, provider.ProviderKey, nil, resp.Error)
		logVolcengineGenerateFailure(ctx, task, provider, modelItem, volcErr)
		return nil, volcErr
	}
	if len(resp.Data) == 0 || resp.Data[0] == nil {
		return nil, gerror.New("Volcengine 返回结果为空")
	}

	resultImage := resp.Data[0]
	var resultImageName string
	var resultImageUrl string
	if resultImage.B64Json != nil && strings.TrimSpace(*resultImage.B64Json) != "" {
		resultImageName, resultImageUrl, err = saveGeneratedImageWithFormat(ctx, *resultImage.B64Json, task.TaskNo, saveOutputFormat)
	} else if resultImage.Url != nil && strings.TrimSpace(*resultImage.Url) != "" {
		resultImageName, resultImageUrl, err = saveGeneratedImageFromURL(ctx, *resultImage.Url, task.TaskNo, saveOutputFormat)
	} else {
		return nil, gerror.New("Volcengine 未返回可用的结果图片")
	}
	if err != nil {
		return nil, err
	}

	resultSummary := fmt.Sprintf("服务商 %s / 模型 %s 已完成试衣生成（素材：%s + %s）。", provider.ProviderKey, modelItem.ModelKey, task.ModelImageName, task.GarmentImageName)
	return &tryOnGenerateResult{ResultImageName: resultImageName, ResultImageUrl: resultImageUrl, ResultSummary: resultSummary}, nil
}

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

func logVolcengineGenerateFailure(ctx context.Context, task *entity.AiTryOnTask, provider *entity.AiProvider, modelItem *entity.AiModel, err error) {
	taskNo := ""
	providerKey := ""
	modelKey := ""
	if task != nil {
		taskNo = strings.TrimSpace(task.TaskNo)
	}
	if provider != nil {
		providerKey = strings.TrimSpace(provider.ProviderKey)
	}
	if modelItem != nil {
		modelKey = strings.TrimSpace(modelItem.ModelKey)
	}

	var userErr *tryOnUserFacingError
	if gerror.As(err, &userErr) {
		g.Log().Errorf(ctx, "volcengine try-on generate failed, taskNo=%s, providerKey=%s, modelKey=%s, code=%s, requestId=%s, message=%s, userMessage=%s, err=%v", taskNo, providerKey, modelKey, userErr.Code, userErr.RequestID, userErr.RawMessage, userErr.UserMessage, userErr.Cause)
		return
	}
	g.Log().Errorf(ctx, "volcengine try-on generate failed, taskNo=%s, providerKey=%s, modelKey=%s, err=%v", taskNo, providerKey, modelKey, err)
}
