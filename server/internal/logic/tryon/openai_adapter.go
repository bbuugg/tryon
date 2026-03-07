package tryon

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	openai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"server/internal/model/entity"
)

// openAIProviderConfig is parsed from entity.AiProvider.ConfigJson.
type openAIProviderConfig struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseURL"`
}

// openAIModelConfig is parsed from entity.AiModel.ConfigJson.
type openAIModelConfig struct {
	Model         string `json:"model"`
	Quality       string `json:"quality"`
	Size          string `json:"size"`
	OutputFormat  string `json:"outputFormat"`
	InputFidelity string `json:"inputFidelity"`
}

func (a *openAITryOnAdapter) Generate(
	ctx context.Context,
	task *entity.AiTryOnTask,
	provider *entity.AiProvider,
	modelItem *entity.AiModel,
) (*tryOnGenerateResult, error) {
	// 1. Parse provider config (apiKey, baseURL).
	var pCfg openAIProviderConfig
	if provider.ConfigJson != "" {
		if err := json.Unmarshal([]byte(provider.ConfigJson), &pCfg); err != nil {
			return nil, gerror.Wrap(err, "解析服务商配置失败")
		}
	}
	// Fall back to global config if not set in DB.
	if pCfg.APIKey == "" {
		pCfg.APIKey = strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.openai.apiKey", "").String())
	}
	if pCfg.BaseURL == "" {
		pCfg.BaseURL = strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.openai.baseURL", "").String())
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
	if mCfg.Model == "" {
		mCfg.Model = strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.openai.model", "gpt-image-1").String())
	}
	if mCfg.Model == "" {
		return nil, gerror.New("OpenAI 模型名称未配置")
	}

	// 3. Resolve image URLs to local paths and open files.
	modelImagePath, err := resolveUploadUrlToLocalPath(ctx, task.ModelImageUrl)
	if err != nil {
		return nil, gerror.Wrap(err, "解析模特图路径失败")
	}
	garmentImagePath, err := resolveUploadUrlToLocalPath(ctx, task.GarmentImageUrl)
	if err != nil {
		return nil, gerror.Wrap(err, "解析服装图路径失败")
	}

	modelFile, err := os.Open(modelImagePath)
	if err != nil {
		return nil, gerror.Wrapf(err, "打开模特图失败: %s", modelImagePath)
	}
	defer modelFile.Close()

	garmentFile, err := os.Open(garmentImagePath)
	if err != nil {
		return nil, gerror.Wrapf(err, "打开服装图失败: %s", garmentImagePath)
	}
	defer garmentFile.Close()

	// 4. Build OpenAI client.
	opts := []option.RequestOption{option.WithAPIKey(pCfg.APIKey)}
	if pCfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(pCfg.BaseURL))
	}
	client := openai.NewClient(opts...)

	// 5. Build prompt combining task prompt and metadata.
	prompt := buildOpenAIPrompt(task)

	// 6. Build ImageEditParams.
	// The SDK's ImageEditParamsImageUnion accepts either OfFile (single io.Reader)
	// or OfFileArray (multiple io.Readers). We pass the model image first, garment second.
	modelReader := openai.File(modelFile, modelFile.Name(), "image/png")
	garmentReader := openai.File(garmentFile, garmentFile.Name(), "image/png")
	params := openai.ImageEditParams{
		Image:  openai.ImageEditParamsImageUnion{OfFileArray: []io.Reader{modelReader, garmentReader}},
		Prompt: prompt,
		Model:  openai.ImageModel(mCfg.Model),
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

	// 8. Save result image (prefer b64_json; URL mode is not supported for GPT-image models).
	b64Data := resp.Data[0].B64JSON
	resultImageName, resultImageUrl, err := saveGeneratedImage(ctx, b64Data, task.TaskNo)
	if err != nil {
		return nil, err
	}

	// 9. Build summary.
	resultSummary := fmt.Sprintf(
		"服务商 %s / 模型 %s 已完成试衣生成（素材：%s + %s）。",
		provider.ProviderKey,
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

func buildOpenAIPrompt(task *entity.AiTryOnTask) string {
	prompt := task.Prompt
	if prompt == "" {
		prompt = "Please apply the garment to the model, keeping the model's pose and the garment's appearance as faithful as possible."
	}
	// Append structured metadata so the model has full context.
	prompt += fmt.Sprintf(
		" Garment type: %s. Fit priority: %s. Garment retention strength: %d%%.",
		task.GarmentType,
		task.FitPriority,
		task.Strength,
	)
	return prompt
}
