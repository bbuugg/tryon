package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	openai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"server/internal/consts"
	"server/internal/logic/aitask"
	"server/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
)

type openAIConnector struct{}

func init() {
	aitask.RegisterConnector(consts.TryOnProviderKeyOpenAI, &openAIConnector{})
}

// openAIProviderConfig is parsed from entity.AiProvider.ConfigJson.
type openAIProviderConfig struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseURL"`
}

// openAIModelConfig is parsed from entity.AiModel.ConfigJson.
type openAIModelConfig struct {
	Quality       string `json:"quality"`
	Size          string `json:"size"`
	OutputFormat  string `json:"outputFormat"`
	InputFidelity string `json:"inputFidelity"`
}

func (a *openAIConnector) Generate(ctx context.Context, req *aitask.TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*aitask.TaskResult, error) {
	switch req.Type {
	case consts.AiTaskTypeImageTryOn:
		return a.generateTryOn(ctx, req, provider, modelItem)
	default:
		return nil, gerror.Newf("OpenAI 不支持任务类型: %s", req.Type)
	}
}

func (a *openAIConnector) GetStatus(ctx context.Context, taskID string, provider *entity.AiProvider) (*aitask.TaskResult, error) {
	return nil, gerror.New("OpenAI 不支持异步任务状态查询")
}

func (a *openAIConnector) generateTryOn(ctx context.Context, req *aitask.TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*aitask.TaskResult, error) {
	// 1. Parse provider config (apiKey, baseURL).
	var pCfg openAIProviderConfig
	if provider.ConfigJson != "" {
		if err := json.Unmarshal([]byte(provider.ConfigJson), &pCfg); err != nil {
			return nil, gerror.Wrap(err, "解析服务商配置失败")
		}
	}
	if pCfg.APIKey == "" {
		return nil, gerror.New("OpenAI API Key 未配置")
	}

	// 2. Parse model config.
	var mCfg openAIModelConfig
	if modelItem.ConfigJson != "" {
		if err := json.Unmarshal([]byte(modelItem.ConfigJson), &mCfg); err != nil {
			return nil, gerror.Wrap(err, "解析模型配置失败")
		}
	}

	// 3. Resolve image URLs to local paths and open files.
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

	modelFile, err := os.Open(modelImagePath)
	if err != nil {
		return nil, gerror.Wrapf(err, "打开模特图失败: %s", modelImagePath)
	}
	defer modelFile.Close()

	garmentFile, err := os.Open(garmentImagePath)
	if err != nil {
		return nil, gerror.Wrapf(err, "打开服饰图失败: %s", garmentImagePath)
	}
	defer garmentFile.Close()

	// 4. Build OpenAI client.
	opts := []option.RequestOption{option.WithAPIKey(pCfg.APIKey)}
	if pCfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(pCfg.BaseURL))
	}
	client := openai.NewClient(opts...)

	// 5. Build prompt.
	prompt := req.Prompt

	// 6. Build ImageEditParams.
	modelReader := openai.File(modelFile, modelFile.Name(), "image/png")
	garmentReader := openai.File(garmentFile, garmentFile.Name(), "image/png")
	params := openai.ImageEditParams{
		Image:  openai.ImageEditParamsImageUnion{OfFileArray: []io.Reader{modelReader, garmentReader}},
		Prompt: prompt,
		Model:  modelItem.ModelKey,
	}
	if mCfg.Quality != "" {
		params.Quality = openai.ImageEditParamsQuality(mCfg.Quality)
	}
	if mCfg.Size != "" {
		params.Size = openai.ImageEditParamsSize(mCfg.Size)
	}
	if mCfg.OutputFormat != "" {
		params.OutputFormat = openai.ImageEditParamsOutputFormat(mCfg.OutputFormat)
	}
	if mCfg.InputFidelity != "" {
		params.InputFidelity = openai.ImageEditParamsInputFidelity(mCfg.InputFidelity)
	}

	// 7. Call OpenAI Images.Edit.
	resp, err := client.Images.Edit(ctx, params)
	if err != nil {
		return nil, gerror.Wrap(err, "调用OpenAI Images.Edit失败")
	}
	if len(resp.Data) == 0 {
		return nil, gerror.New("OpenAI 返回结果为空")
	}

	// 8. Save result image.
	b64Data := resp.Data[0].B64JSON
	resultImageName, resultImageUrl, err := aitask.SaveGeneratedImage(ctx, b64Data, req.TaskNo)
	if err != nil {
		return nil, err
	}

	// 9. Build summary.
	resultSummary := fmt.Sprintf(
		"服务商 %s / 模型 %s 已完成试衣生成（素材：%s + %s）。",
		provider.ProviderKey,
		modelItem.ModelKey,
		modelImageName,
		garmentImageName,
	)

	return &aitask.TaskResult{
		ResultName:    resultImageName,
		ResultURL:     resultImageUrl,
		ResultSummary: resultSummary,
	}, nil
}
