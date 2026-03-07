package tryon

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"github.com/volcengine/volcengine-go-sdk/volcengine"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"server/internal/model/entity"
)

const defaultVolcengineBaseURL = "https://ark.cn-beijing.volces.com/api/v3"

type volcengineTryOnAdapter struct{}

type volcengineProviderConfig struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseURL"`
}

type volcengineModelConfig struct {
	Model          string `json:"model"`
	Size           string `json:"size"`
	OutputFormat   string `json:"outputFormat"`
	ResponseFormat string `json:"responseFormat"`
	Watermark      *bool  `json:"watermark"`
}

func (a *volcengineTryOnAdapter) Generate(ctx context.Context, task *entity.AiTryOnTask, provider *entity.AiProvider, modelItem *entity.AiModel) (*tryOnGenerateResult, error) {
	var pCfg volcengineProviderConfig
	if provider.ConfigJson != "" {
		if err := json.Unmarshal([]byte(provider.ConfigJson), &pCfg); err != nil {
			return nil, gerror.Wrap(err, "解析火山服务商配置失败")
		}
	}
	if pCfg.APIKey == "" {
		pCfg.APIKey = strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.volcengine.apiKey", "").String())
	}
	if pCfg.BaseURL == "" {
		pCfg.BaseURL = strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.volcengine.baseURL", defaultVolcengineBaseURL).String())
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
	if mCfg.Model == "" {
		mCfg.Model = strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.volcengine.model", "").String())
	}
	if mCfg.Size == "" {
		mCfg.Size = strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.volcengine.size", "2K").String())
	}
	if mCfg.OutputFormat == "" {
		mCfg.OutputFormat = strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.volcengine.outputFormat", "png").String())
	}
	if mCfg.ResponseFormat == "" {
		mCfg.ResponseFormat = strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.volcengine.responseFormat", arkmodel.GenerateImagesResponseFormatBase64).String())
	}
	if mCfg.Watermark == nil {
		watermark := g.Cfg().MustGet(ctx, "tryon.volcengine.watermark", false).Bool()
		mCfg.Watermark = &watermark
	}
	if mCfg.Model == "" {
		return nil, gerror.New("Volcengine 模型名称未配置")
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
	outputFormat, outputFormatText, err := normalizeVolcengineOutputFormat(mCfg.OutputFormat)
	if err != nil {
		return nil, err
	}

	client := arkruntime.NewClientWithApiKey(pCfg.APIKey, arkruntime.WithBaseUrl(pCfg.BaseURL))
	generateReq := arkmodel.GenerateImagesRequest{
		Model:          mCfg.Model,
		Prompt:         buildTryOnPrompt(task),
		Image:          []string{modelImageDataURL, garmentImageDataURL},
		ResponseFormat: volcengine.String(responseFormat),
		Watermark:      volcengine.Bool(*mCfg.Watermark),
		OutputFormat:   outputFormat,
	}
	if mCfg.Size != "" {
		generateReq.Size = volcengine.String(mCfg.Size)
	}

	resp, err := client.GenerateImages(ctx, generateReq)
	if err != nil {
		return nil, gerror.Wrap(err, "调用 Volcengine GenerateImages 失败")
	}
	if resp.Error != nil {
		return nil, gerror.Newf("Volcengine 返回错误[%s]: %s", resp.Error.Code, resp.Error.Message)
	}
	if len(resp.Data) == 0 || resp.Data[0] == nil {
		return nil, gerror.New("Volcengine 返回结果为空")
	}

	resultImage := resp.Data[0]
	var resultImageName string
	var resultImageUrl string
	if resultImage.B64Json != nil && strings.TrimSpace(*resultImage.B64Json) != "" {
		resultImageName, resultImageUrl, err = saveGeneratedImageWithFormat(ctx, *resultImage.B64Json, task.TaskNo, outputFormatText)
	} else if resultImage.Url != nil && strings.TrimSpace(*resultImage.Url) != "" {
		resultImageName, resultImageUrl, err = saveGeneratedImageFromURL(ctx, *resultImage.Url, task.TaskNo, outputFormatText)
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
