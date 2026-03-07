package tryon

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"

	"server/internal/model"
)

func (s *sTryOn) UploadFile(ctx context.Context, in model.TryOnUploadFileInput) (out *model.TryOnUploadFileOutput, err error) {
	in.AssetType = strings.TrimSpace(in.AssetType)
	if !isValidAssetType(in.AssetType) {
		return nil, gerror.New("非法素材类型")
	}

	request := g.RequestFromCtx(ctx)
	if request == nil {
		return nil, gerror.New("请求上下文不存在")
	}

	file := request.GetUploadFile("file")
	if file == nil {
		return nil, gerror.New("请上传图片文件")
	}
	if err = validateImageUpload(file); err != nil {
		return nil, err
	}

	uploadRoot := strings.TrimRight(g.Cfg().MustGet(ctx, "tryon.uploadDir", "resource/public/uploads/try-on").String(), "\\/")
	datePath := gtime.Now().Format("Ymd")
	saveDir := filepath.Join(uploadRoot, datePath)
	if err = os.MkdirAll(saveDir, 0o755); err != nil {
		return nil, gerror.Wrap(err, "创建上传目录失败")
	}

	savedName, err := file.Save(saveDir, true)
	if err != nil {
		return nil, gerror.Wrap(err, "保存上传文件失败")
	}

	urlPrefix := "/" + strings.Trim(strings.ReplaceAll(g.Cfg().MustGet(ctx, "tryon.uploadUrlPrefix", "/uploads/try-on").String(), "\\", "/"), "/")
	fileURL := fmt.Sprintf("%s/%s/%s", urlPrefix, datePath, savedName)

	return &model.TryOnUploadFileOutput{
		AssetType: in.AssetType,
		FileName:  savedName,
		FileUrl:   fileURL,
	}, nil
}

// resolveUploadUrlToLocalPath converts a relative upload URL (e.g. /uploads/try-on/20240101/abc.png)
// to an absolute local filesystem path under the configured uploadDir.
func resolveUploadUrlToLocalPath(ctx context.Context, fileUrl string) (string, error) {
	fileUrl = strings.TrimSpace(fileUrl)
	if fileUrl == "" {
		return "", gerror.New("文件URL不能为空")
	}

	uploadRoot := strings.TrimRight(
		g.Cfg().MustGet(ctx, "tryon.uploadDir", "resource/public/uploads/try-on").String(),
		"\\/",
	)
	urlPrefix := "/" + strings.Trim(
		strings.ReplaceAll(
			g.Cfg().MustGet(ctx, "tryon.uploadUrlPrefix", "/uploads/try-on").String(),
			"\\", "/",
		),
		"/",
	)

	// Strip the URL prefix to get the relative path under uploadRoot.
	rel := strings.TrimPrefix(fileUrl, urlPrefix)
	if rel == fileUrl {
		// URL doesn't start with the expected prefix; treat the whole URL as a relative path.
		rel = fileUrl
	}
	rel = strings.TrimLeft(strings.ReplaceAll(rel, "\\", "/"), "/")
	return filepath.Join(uploadRoot, filepath.FromSlash(rel)), nil
}

// saveGeneratedImage decodes a base64-encoded image and saves it to
// the upload directory. Returns the saved filename and its public URL.
func saveGeneratedImage(ctx context.Context, b64Data string, taskNo string) (fileName string, fileUrl string, err error) {
	return saveGeneratedImageWithFormat(ctx, b64Data, taskNo, "png")
}

func saveGeneratedImageWithFormat(ctx context.Context, b64Data string, taskNo string, format string) (fileName string, fileUrl string, err error) {
	if b64Data == "" {
		return "", "", gerror.New("生成图片数据为空")
	}
	imgBytes, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		return "", "", gerror.Wrap(err, "解码生成图片失败")
	}
	return saveGeneratedImageBytes(ctx, imgBytes, taskNo, format)
}

func saveGeneratedImageFromURL(ctx context.Context, imageUrl string, taskNo string, defaultFormat string) (fileName string, fileUrl string, err error) {
	imageUrl = strings.TrimSpace(imageUrl)
	if imageUrl == "" {
		return "", "", gerror.New("生成图片URL为空")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageUrl, nil)
	if err != nil {
		return "", "", gerror.Wrap(err, "创建结果图下载请求失败")
	}

	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", "", gerror.Wrap(err, "下载结果图失败")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", gerror.Newf("下载结果图失败，状态码: %d", resp.StatusCode)
	}

	imgBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", gerror.Wrap(err, "读取结果图内容失败")
	}

	format := normalizeImageFormat(filepath.Ext(path.Base(imageUrl)))
	if format == "" {
		format = normalizeImageFormat(resp.Header.Get("Content-Type"))
	}
	if format == "" {
		format = defaultFormat
	}
	return saveGeneratedImageBytes(ctx, imgBytes, taskNo, format)
}

func saveGeneratedImageBytes(ctx context.Context, imgBytes []byte, taskNo string, format string) (fileName string, fileUrl string, err error) {
	if len(imgBytes) == 0 {
		return "", "", gerror.New("生成图片内容为空")
	}

	uploadRoot := strings.TrimRight(
		g.Cfg().MustGet(ctx, "tryon.uploadDir", "resource/public/uploads/try-on").String(),
		"\\/",
	)
	datePath := gtime.Now().Format("Ymd")
	saveDir := filepath.Join(uploadRoot, datePath)
	if err = os.MkdirAll(saveDir, 0o755); err != nil {
		return "", "", gerror.Wrap(err, "创建结果图目录失败")
	}

	format = normalizeImageFormat(format)
	if format == "" {
		format = "png"
	}
	fileName = buildResultImageName(fmt.Sprintf("%s.%s", taskNo, format))
	savePath := filepath.Join(saveDir, fileName)
	if err = os.WriteFile(savePath, imgBytes, 0o644); err != nil {
		return "", "", gerror.Wrap(err, "保存结果图失败")
	}

	urlPrefix := "/" + strings.Trim(
		strings.ReplaceAll(
			g.Cfg().MustGet(ctx, "tryon.uploadUrlPrefix", "/uploads/try-on").String(),
			"\\", "/",
		),
		"/",
	)
	fileUrl = fmt.Sprintf("%s/%s/%s", urlPrefix, datePath, fileName)
	return fileName, fileUrl, nil
}

func normalizeImageFormat(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.TrimPrefix(value, ".")
	value = strings.TrimSpace(strings.Split(value, ";")[0])
	if strings.HasPrefix(value, "image/") {
		value = strings.TrimPrefix(value, "image/")
	}
	switch value {
	case "jpg", "jpeg":
		return "jpg"
	case "png":
		return "png"
	case "webp":
		return "webp"
	default:
		return ""
	}
}

func encodeLocalImageAsDataURL(filePath string) (string, error) {
	imgBytes, err := os.ReadFile(filePath)
	if err != nil {
		return "", gerror.Wrapf(err, "读取图片失败: %s", filePath)
	}
	if len(imgBytes) == 0 {
		return "", gerror.Newf("图片内容为空: %s", filePath)
	}

	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(filePath)))
	if contentType == "" {
		contentType = http.DetectContentType(imgBytes)
	}
	if contentType == "" || !strings.HasPrefix(contentType, "image/") {
		contentType = "image/png"
	}

	return fmt.Sprintf("data:%s;base64,%s", contentType, base64.StdEncoding.EncodeToString(imgBytes)), nil
}

func validateImageUpload(file *ghttp.UploadFile) error {
	if file == nil {
		return gerror.New("上传文件不能为空")
	}
	if file.Size > 10*1024*1024 {
		return gerror.New("图片大小不能超过10MB")
	}

	contentType := strings.ToLower(file.Header.Get("Content-Type"))
	if contentType != "" && !strings.HasPrefix(contentType, "image/") {
		return gerror.New("仅支持图片文件上传")
	}

	switch strings.ToLower(filepath.Ext(file.Filename)) {
	case ".jpg", ".jpeg", ".png", ".webp":
		return nil
	default:
		if strings.HasPrefix(contentType, "image/") {
			return nil
		}
		return gerror.New("仅支持 jpg/jpeg/png/webp 图片")
	}
}
