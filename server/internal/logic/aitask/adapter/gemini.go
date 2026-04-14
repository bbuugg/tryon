package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"google.golang.org/genai"

	"server/internal/consts"
	"server/internal/logic/aitask"
	"server/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
)

type geminiConnector struct{}

func init() {
	aitask.RegisterConnector(consts.TryOnProviderKeyGemini, &geminiConnector{})
}

type geminiProviderConfig struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseURL"`
}

type geminiModelConfig struct {
	AspectRatio string `json:"aspectRatio"`
	ImageSize   string `json:"imageSize"`
}

func (a *geminiConnector) Generate(ctx context.Context, req *aitask.TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*aitask.TaskResult, error) {
	switch req.Type {
	case consts.AiTaskTypeImageTryOn:
		return a.generateTryOn(ctx, req, provider, modelItem)
	default:
		return nil, gerror.Newf("Gemini 不支持任务类型: %s", req.Type)
	}
}

func (a *geminiConnector) GetStatus(ctx context.Context, taskID string, provider *entity.AiProvider) (*aitask.TaskResult, error) {
	return nil, gerror.New("Gemini 不支持异步任务状态查询")
}

func (a *geminiConnector) generateTryOn(ctx context.Context, req *aitask.TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*aitask.TaskResult, error) {
	var pCfg geminiProviderConfig
	if provider.ConfigJson != "" {
		if err := json.Unmarshal([]byte(provider.ConfigJson), &pCfg); err != nil {
			return nil, gerror.Wrap(err, "解析 Gemini 服务商配置失败")
		}
	}
	if pCfg.APIKey == "" {
		return nil, gerror.New("Gemini API Key 未配置")
	}

	var mCfg geminiModelConfig
	if modelItem.ConfigJson != "" {
		if err := json.Unmarshal([]byte(modelItem.ConfigJson), &mCfg); err != nil {
			return nil, gerror.Wrap(err, "解析 Gemini 模型配置失败")
		}
	}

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

	modelImageBytes, err := os.ReadFile(modelImagePath)
	if err != nil {
		return nil, gerror.Wrapf(err, "读取模特图失败: %s", modelImagePath)
	}
	if len(modelImageBytes) == 0 {
		return nil, gerror.Newf("模特图内容为空: %s", modelImagePath)
	}

	garmentImageBytes, err := os.ReadFile(garmentImagePath)
	if err != nil {
		return nil, gerror.Wrapf(err, "读取服饰图失败: %s", garmentImagePath)
	}
	if len(garmentImageBytes) == 0 {
		return nil, gerror.Newf("服饰图内容为空: %s", garmentImagePath)
	}

	clientConfig := &genai.ClientConfig{
		APIKey:  pCfg.APIKey,
		Backend: genai.BackendGeminiAPI,
	}
	if strings.TrimSpace(pCfg.BaseURL) != "" {
		clientConfig.HTTPOptions = genai.HTTPOptions{BaseURL: strings.TrimSpace(pCfg.BaseURL)}
	}

	client, err := genai.NewClient(ctx, clientConfig)
	if err != nil {
		return nil, gerror.Wrap(err, "创建 Gemini Client 失败")
	}

	imageConfig, err := buildGeminiImageConfig(mCfg)
	if err != nil {
		return nil, err
	}

	contents := []*genai.Content{
		genai.NewContentFromParts([]*genai.Part{
			{
				InlineData: &genai.Blob{
					MIMEType: aitask.DetectLocalImageMIMEType(modelImagePath, modelImageBytes),
					Data:     modelImageBytes,
				},
			},
			{
				InlineData: &genai.Blob{
					MIMEType: aitask.DetectLocalImageMIMEType(garmentImagePath, garmentImageBytes),
					Data:     garmentImageBytes,
				},
			},
			genai.NewPartFromText(req.Prompt),
		}, genai.RoleUser),
	}

	config := &genai.GenerateContentConfig{
		ResponseModalities: []string{string(genai.ModalityImage)},
		ImageConfig:        imageConfig,
	}

	resp, err := client.Models.GenerateContent(ctx, modelItem.ModelKey, contents, config)
	if err != nil {
		return nil, gerror.Wrap(err, "调用 Gemini GenerateContent 失败")
	}

	resultBytes, resultMIMEType, err := extractGeminiGeneratedImage(resp)
	if err != nil {
		return nil, err
	}

	resultImageName, resultImageURL, err := aitask.SaveGeneratedImageBytes(ctx, resultBytes, req.TaskNo, aitask.NormalizeImageFormat(resultMIMEType))
	if err != nil {
		return nil, err
	}

	resultSummary := fmt.Sprintf(
		"服务商 %s / 模型 %s 已完成试衣生成（素材：%s + %s）。",
		provider.ProviderKey,
		modelItem.ModelKey,
		modelImageName,
		garmentImageName,
	)

	return &aitask.TaskResult{
		ResultName:    resultImageName,
		ResultURL:     resultImageURL,
		ResultSummary: resultSummary,
	}, nil
}

func buildGeminiImageConfig(cfg geminiModelConfig) (*genai.ImageConfig, error) {
	aspectRatio, err := normalizeGeminiAspectRatio(cfg.AspectRatio)
	if err != nil {
		return nil, err
	}
	imageSize, err := normalizeGeminiImageSize(cfg.ImageSize)
	if err != nil {
		return nil, err
	}
	if aspectRatio == "" && imageSize == "" {
		return nil, nil
	}
	return &genai.ImageConfig{AspectRatio: aspectRatio, ImageSize: imageSize}, nil
}

func normalizeGeminiAspectRatio(value string) (string, error) {
	value = strings.TrimSpace(value)
	switch value {
	case "", "1:1", "2:3", "3:2", "3:4", "4:3", "9:16", "16:9", "21:9":
		return value, nil
	default:
		return "", gerror.Newf("不支持的 Gemini aspectRatio: %s", value)
	}
}

func normalizeGeminiImageSize(value string) (string, error) {
	value = strings.ToUpper(strings.TrimSpace(value))
	switch value {
	case "", "1K", "2K", "4K":
		return value, nil
	default:
		return "", gerror.Newf("不支持的 Gemini imageSize: %s", value)
	}
}

func extractGeminiGeneratedImage(resp *genai.GenerateContentResponse) ([]byte, string, error) {
	if resp == nil || len(resp.Candidates) == 0 {
		return nil, "", gerror.New("Gemini 返回结果为空")
	}
	for _, candidate := range resp.Candidates {
		if candidate == nil || candidate.Content == nil {
			continue
		}
		for _, part := range candidate.Content.Parts {
			if part == nil || part.InlineData == nil || len(part.InlineData.Data) == 0 {
				continue
			}
			return part.InlineData.Data, part.InlineData.MIMEType, nil
		}
	}
	return nil, "", gerror.New("Gemini 未返回可用的结果图片")
}
