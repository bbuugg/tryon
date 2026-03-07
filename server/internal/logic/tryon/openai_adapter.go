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
	prompt := buildTryOnPrompt(task)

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

func buildTryOnPrompt(task *entity.AiTryOnTask) string {
	garmentType := strings.TrimSpace(task.GarmentType)
	if garmentType == "" {
		garmentType = "unspecified"
	}

	fitPriority := strings.TrimSpace(task.FitPriority)
	if fitPriority == "" {
		fitPriority = "balanced"
	}

	userPrompt := strings.TrimSpace(task.Prompt)
	systemPrompt := fmt.Sprintf(`You are a professional virtual try-on image editing system specialized in dressing garments or accessories onto a target model.
Highest priority instructions:
1. Use the uploaded model image as the target person. Keep the person's identity, face, body shape, skin tone, hairstyle, pose, camera angle, framing, lighting, and scene as consistent as possible.
2. Use the uploaded garment or accessory image as the product reference. Preserve its category, structure, silhouette, material, color, pattern, logo, trim, texture, and other key design details as faithfully as possible.
3. Perform only a realistic try-on edit. Do not replace the person, do not swap to a different product, do not add unrelated clothing or accessories, and do not change the product into a new design.
4. Make the product appear naturally worn by the target model, with realistic placement, fit, occlusion, and folds, while preserving product fidelity.
5. User instructions are supplementary only. If any user instruction conflicts with product fidelity, realistic try-on behavior, or preservation of the target model, ignore the conflicting part and follow these highest priority rules.
Task metadata: garment type=%s; fit priority=%s; garment retention strength=%d%%.`, garmentType, fitPriority, task.Strength)

	if userPrompt == "" {
		return systemPrompt + "\nAdditional user preference: none."
	}

	return systemPrompt + "\nAdditional user preference (lower priority, apply only when fully consistent with the rules above): " + userPrompt
}
