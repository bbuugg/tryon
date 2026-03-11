package tryon

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"server/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

const (
	defaultAliyunQwenBaseURL = "https://dashscope.aliyuncs.com/api/v1"
	aliyunQwenGenerationPath = "/services/aigc/multimodal-generation/generation"
)

type aliyunQwenTryOnAdapter struct{}

type aliyunQwenProviderConfig struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseURL"`
}

type aliyunQwenModelConfig struct {
	N              int    `json:"n"`
	Size           string `json:"size"`
	NegativePrompt string `json:"negativePrompt"`
	Watermark      *bool  `json:"watermark"`
	PromptExtend   *bool  `json:"promptExtend"`
	Seed           *int64 `json:"seed"`
}

type aliyunQwenGenerationRequest struct {
	Model      string                         `json:"model"`
	Input      aliyunQwenGenerationInput      `json:"input"`
	Parameters *aliyunQwenGenerationParameter `json:"parameters,omitempty"`
}

type aliyunQwenGenerationInput struct {
	Messages []aliyunQwenMessage `json:"messages"`
}

type aliyunQwenMessage struct {
	Role    string                     `json:"role"`
	Content []aliyunQwenMessageContent `json:"content"`
}

type aliyunQwenMessageContent struct {
	Image string `json:"image,omitempty"`
	Text  string `json:"text,omitempty"`
}

type aliyunQwenGenerationParameter struct {
	N              int    `json:"n,omitempty"`
	Size           string `json:"size,omitempty"`
	NegativePrompt string `json:"negative_prompt,omitempty"`
	Watermark      *bool  `json:"watermark,omitempty"`
	PromptExtend   *bool  `json:"prompt_extend,omitempty"`
	Seed           *int64 `json:"seed,omitempty"`
}

type aliyunQwenGenerationResponse struct {
	RequestID string                     `json:"request_id"`
	Code      string                     `json:"code"`
	Message   string                     `json:"message"`
	Output    aliyunQwenGenerationOutput `json:"output"`
}

type aliyunQwenGenerationOutput struct {
	Choices []aliyunQwenGenerationChoice `json:"choices"`
}

type aliyunQwenGenerationChoice struct {
	Message aliyunQwenMessage `json:"message"`
}

func (a *aliyunQwenTryOnAdapter) Generate(ctx context.Context, task *entity.AiTryOnTask, provider *entity.AiProvider, modelItem *entity.AiModel) (*tryOnGenerateResult, error) {
	var pCfg aliyunQwenProviderConfig
	if provider.ConfigJson != "" {
		if err := json.Unmarshal([]byte(provider.ConfigJson), &pCfg); err != nil {
			return nil, gerror.Wrap(err, "解析阿里千问服务商配置失败")
		}
	}
	if strings.TrimSpace(pCfg.APIKey) == "" {
		return nil, gerror.New("阿里千问 API Key 未配置")
	}

	var mCfg aliyunQwenModelConfig
	if modelItem.ConfigJson != "" {
		if err := json.Unmarshal([]byte(modelItem.ConfigJson), &mCfg); err != nil {
			return nil, gerror.Wrap(err, "解析阿里千问模型配置失败")
		}
	}
	if err := validateAliyunQwenEditModel(modelItem.ModelKey); err != nil {
		return nil, err
	}

	parameters, err := buildAliyunQwenGenerationParameters(mCfg)
	if err != nil {
		return nil, err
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

	requestBody := aliyunQwenGenerationRequest{
		Model: modelItem.ModelKey,
		Input: aliyunQwenGenerationInput{
			Messages: []aliyunQwenMessage{{
				Role: "user",
				Content: []aliyunQwenMessageContent{
					{Image: modelImageDataURL},
					{Image: garmentImageDataURL},
					{Text: buildAliyunQwenTryOnPrompt(task)},
				},
			}},
		},
		Parameters: parameters,
	}

	requestBytes, err := json.Marshal(requestBody)
	if err != nil {
		return nil, gerror.Wrap(err, "构造阿里千问请求失败")
	}

	endpoint := buildAliyunQwenGenerationEndpoint(pCfg.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(requestBytes)))
	if err != nil {
		return nil, gerror.Wrap(err, "创建阿里千问请求失败")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(pCfg.APIKey))

	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		aliyunErr := newAliyunQwenTryOnError(
			task.TaskNo,
			provider.ProviderKey,
			gerror.Wrap(err, "调用阿里千问图像编辑失败"),
			extractAliyunQwenErrorInfo(0, nil, nil, err),
		)
		logAliyunQwenGenerateFailure(ctx, task, provider, modelItem, aliyunErr)
		return nil, aliyunErr
	}
	defer resp.Body.Close()

	responseBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, gerror.Wrap(err, "读取阿里千问响应失败")
	}

	var response aliyunQwenGenerationResponse
	if len(responseBytes) > 0 {
		if err = json.Unmarshal(responseBytes, &response); err != nil {
			aliyunErr := newAliyunQwenTryOnError(
				task.TaskNo,
				provider.ProviderKey,
				gerror.Wrap(err, "解析阿里千问响应失败"),
				extractAliyunQwenErrorInfo(resp.StatusCode, nil, responseBytes, err),
			)
			logAliyunQwenGenerateFailure(ctx, task, provider, modelItem, aliyunErr)
			return nil, aliyunErr
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var callErr error
		if response.Code != "" || response.Message != "" {
			callErr = gerror.Newf("阿里千问图像编辑调用失败[%s]: %s", response.Code, response.Message)
		} else {
			callErr = gerror.Newf("阿里千问图像编辑调用失败，状态码: %d", resp.StatusCode)
		}
		aliyunErr := newAliyunQwenTryOnError(
			task.TaskNo,
			provider.ProviderKey,
			callErr,
			extractAliyunQwenErrorInfo(resp.StatusCode, &response, responseBytes, callErr),
		)
		logAliyunQwenGenerateFailure(ctx, task, provider, modelItem, aliyunErr)
		return nil, aliyunErr
	}
	if response.Code != "" {
		aliyunErr := newAliyunQwenTryOnError(
			task.TaskNo,
			provider.ProviderKey,
			gerror.Newf("阿里千问图像编辑返回错误[%s]: %s", response.Code, response.Message),
			extractAliyunQwenErrorInfo(resp.StatusCode, &response, responseBytes, nil),
		)
		logAliyunQwenGenerateFailure(ctx, task, provider, modelItem, aliyunErr)
		return nil, aliyunErr
	}

	resultImage, err := extractAliyunQwenGeneratedImage(&response)
	if err != nil {
		return nil, err
	}

	resultImageName, resultImageURL, err := persistAliyunQwenGeneratedImage(ctx, resultImage, task.TaskNo)
	if err != nil {
		return nil, err
	}

	resultSummary := fmt.Sprintf(
		"服务商 %s / 模型 %s 已完成试衣生成（素材：%s + %s）。",
		provider.ProviderKey,
		modelItem.ModelKey,
		task.ModelImageName,
		task.GarmentImageName,
	)

	return &tryOnGenerateResult{
		ResultImageName: resultImageName,
		ResultImageUrl:  resultImageURL,
		ResultSummary:   resultSummary,
	}, nil
}

func buildAliyunQwenGenerationParameters(cfg aliyunQwenModelConfig) (*aliyunQwenGenerationParameter, error) {
	params := &aliyunQwenGenerationParameter{N: 1}
	if cfg.N < 0 {
		return nil, gerror.New("阿里千问 n 不能小于 0")
	}
	if cfg.N > 6 {
		return nil, gerror.New("阿里千问 n 不能大于 6")
	}
	if cfg.N > 0 {
		params.N = cfg.N
	}
	if cfg.Seed != nil && (*cfg.Seed < 0 || *cfg.Seed > 2147483647) {
		return nil, gerror.New("阿里千问 seed 取值范围必须在 0 到 2147483647 之间")
	}
	params.Size = strings.TrimSpace(cfg.Size)
	params.NegativePrompt = strings.TrimSpace(cfg.NegativePrompt)
	params.Watermark = cfg.Watermark
	params.PromptExtend = cfg.PromptExtend
	params.Seed = cfg.Seed
	return params, nil
}

func validateAliyunQwenEditModel(model string) error {
	rawModel := strings.TrimSpace(model)
	normalizedModel := strings.ToLower(rawModel)
	if normalizedModel == "" {
		return gerror.New("阿里千问图像编辑模型不能为空")
	}

	if strings.HasPrefix(normalizedModel, "qwen-image-edit") || strings.HasPrefix(normalizedModel, "qwen-image-2.0") {
		return nil
	}

	supportedModels := "qwen-image-edit-max、qwen-image-edit-plus、qwen-image-edit、qwen-image-2.0、qwen-image-2.0-pro"
	if strings.HasPrefix(normalizedModel, "wan") {
		return gerror.Newf("阿里千问图像编辑适配器不支持模型 %s：该模型属于万相图像/视频生成系列，请改用图像编辑模型，如 %s", rawModel, supportedModels)
	}
	if strings.HasPrefix(normalizedModel, "qwen-image-max") || strings.HasPrefix(normalizedModel, "qwen-image-plus") || strings.HasPrefix(normalizedModel, "qwen-image") {
		return gerror.Newf("阿里千问图像编辑适配器不支持模型 %s：该模型属于千问文生图模型，请改用图像编辑模型，如 %s", rawModel, supportedModels)
	}

	return gerror.Newf("阿里千问图像编辑适配器暂不支持模型 %s：当前仅支持图像编辑模型，如 %s", rawModel, supportedModels)
}

func buildAliyunQwenGenerationEndpoint(baseURL string) string {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = defaultAliyunQwenBaseURL
	}
	if strings.HasSuffix(baseURL, aliyunQwenGenerationPath) {
		return baseURL
	}
	if strings.HasSuffix(baseURL, "/api/v1") {
		return baseURL + aliyunQwenGenerationPath
	}
	return baseURL + "/api/v1" + aliyunQwenGenerationPath
}

func buildAliyunQwenTryOnPrompt(task *entity.AiTryOnTask) string {
	return strings.Join([]string{
		"Image order: image 1 is the target model photo, image 2 is the garment or accessory reference photo.",
		buildTryOnPrompt(task),
	}, "\n")
}

func extractAliyunQwenGeneratedImage(resp *aliyunQwenGenerationResponse) (string, error) {
	if resp == nil || len(resp.Output.Choices) == 0 {
		return "", gerror.New("阿里千问返回结果为空")
	}
	for _, choice := range resp.Output.Choices {
		for _, item := range choice.Message.Content {
			if strings.TrimSpace(item.Image) != "" {
				return strings.TrimSpace(item.Image), nil
			}
		}
	}
	return "", gerror.New("阿里千问未返回可用的结果图片")
}

func persistAliyunQwenGeneratedImage(ctx context.Context, imageValue string, taskNo string) (string, string, error) {
	imageValue = strings.TrimSpace(imageValue)
	if strings.HasPrefix(strings.ToLower(imageValue), "data:image/") {
		format, b64Data, err := parseAliyunQwenDataURL(imageValue)
		if err != nil {
			return "", "", err
		}
		return saveGeneratedImageWithFormat(ctx, b64Data, taskNo, format)
	}
	return saveGeneratedImageFromURL(ctx, imageValue, taskNo, "png")
}

func parseAliyunQwenDataURL(value string) (string, string, error) {
	parts := strings.SplitN(strings.TrimSpace(value), ",", 2)
	if len(parts) != 2 {
		return "", "", gerror.New("阿里千问返回了非法 data URL 图片")
	}
	header := strings.ToLower(parts[0])
	if !strings.HasPrefix(header, "data:") || !strings.Contains(header, ";base64") {
		return "", "", gerror.New("阿里千问返回了不支持的图片数据格式")
	}
	format := normalizeImageFormat(strings.TrimPrefix(strings.Split(header, ";")[0], "data:"))
	if format == "" {
		format = "png"
	}
	return format, strings.TrimSpace(parts[1]), nil
}

func logAliyunQwenGenerateFailure(ctx context.Context, task *entity.AiTryOnTask, provider *entity.AiProvider, modelItem *entity.AiModel, err error) {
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
		g.Log().Errorf(ctx, "aliyun qwen try-on generate failed, taskNo=%s, providerKey=%s, modelKey=%s, code=%s, requestId=%s, message=%s, userMessage=%s, err=%v", taskNo, providerKey, modelKey, userErr.Code, userErr.RequestID, userErr.RawMessage, userErr.UserMessage, userErr.Cause)
		return
	}
	g.Log().Errorf(ctx, "aliyun qwen try-on generate failed, taskNo=%s, providerKey=%s, modelKey=%s, err=%v", taskNo, providerKey, modelKey, err)
}
