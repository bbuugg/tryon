package aitask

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
	"github.com/gogf/gf/v2/os/gtime"
)

// ResolveUploadUrlToLocalPath converts a relative upload URL (e.g. /uploads/20240101/abc.png)
// to an absolute local filesystem path under the configured uploadDir.
func ResolveUploadUrlToLocalPath(ctx context.Context, fileUrl string) (string, error) {
	fileUrl = strings.TrimSpace(fileUrl)
	if fileUrl == "" {
		return "", gerror.New("文件URL不能为空")
	}

	uploadRoot := strings.TrimRight(
		g.Cfg().MustGet(ctx, "app.uploadDir", "resource/public/uploads").String(),
		"\\/",
	)
	urlPrefix := "/" + strings.Trim(
		strings.ReplaceAll(
			g.Cfg().MustGet(ctx, "app.uploadUrlPrefix", "/uploads").String(),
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

// SaveGeneratedImage decodes a base64-encoded image and saves it to
// the upload directory. Returns the saved filename and its public URL.
func SaveGeneratedImage(ctx context.Context, b64Data string, taskNo string) (fileName string, fileUrl string, err error) {
	return SaveGeneratedImageWithFormat(ctx, b64Data, taskNo, "png")
}

// SaveGeneratedImageWithFormat saves a base64 image in the specified format.
func SaveGeneratedImageWithFormat(ctx context.Context, b64Data string, taskNo string, format string) (fileName string, fileUrl string, err error) {
	if b64Data == "" {
		return "", "", gerror.New("生成图片数据为空")
	}
	imgBytes, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		return "", "", gerror.Wrap(err, "解码生成图片失败")
	}
	return SaveGeneratedImageBytes(ctx, imgBytes, taskNo, format)
}

// SaveGeneratedImageFromURL downloads an image from a URL and saves it locally.
func SaveGeneratedImageFromURL(ctx context.Context, imageUrl string, taskNo string, defaultFormat string) (fileName string, fileUrl string, err error) {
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

	format := NormalizeImageFormat(filepath.Ext(path.Base(imageUrl)))
	if format == "" {
		format = NormalizeImageFormat(resp.Header.Get("Content-Type"))
	}
	if format == "" {
		format = defaultFormat
	}
	return SaveGeneratedImageBytes(ctx, imgBytes, taskNo, format)
}

// SaveGeneratedImageBytes saves raw image bytes to the upload directory.
func SaveGeneratedImageBytes(ctx context.Context, imgBytes []byte, taskNo string, format string) (fileName string, fileUrl string, err error) {
	if len(imgBytes) == 0 {
		return "", "", gerror.New("生成图片内容为空")
	}

	uploadRoot := strings.TrimRight(
		g.Cfg().MustGet(ctx, "tryon.uploadDir", "resource/public/uploads").String(),
		"\\/",
	)
	datePath := gtime.Now().Format("Ymd")
	saveDir := filepath.Join(uploadRoot, datePath)
	if err = os.MkdirAll(saveDir, 0o755); err != nil {
		return "", "", gerror.Wrap(err, "创建结果图目录失败")
	}

	format = NormalizeImageFormat(format)
	if format == "" {
		format = "png"
	}
	fileName = BuildResultImageName(fmt.Sprintf("%s.%s", taskNo, format))
	savePath := filepath.Join(saveDir, fileName)
	if err = os.WriteFile(savePath, imgBytes, 0o644); err != nil {
		return "", "", gerror.Wrap(err, "保存结果图失败")
	}

	urlPrefix := "/" + strings.Trim(
		strings.ReplaceAll(
			g.Cfg().MustGet(ctx, "tryon.uploadUrlPrefix", "/uploads").String(),
			"\\", "/",
		),
		"/",
	)
	fileUrl = fmt.Sprintf("%s/%s/%s", urlPrefix, datePath, fileName)
	return fileName, fileUrl, nil
}

// NormalizeImageFormat normalizes an image format string to a standard extension.
func NormalizeImageFormat(value string) string {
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

// EncodeLocalImageAsDataURL reads a local image file and returns a data URL.
func EncodeLocalImageAsDataURL(filePath string) (string, error) {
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

// DetectLocalImageMIMEType detects MIME type from file extension or content.
func DetectLocalImageMIMEType(filePath string, imgBytes []byte) string {
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(filePath)))
	if contentType == "" {
		contentType = http.DetectContentType(imgBytes)
	}
	if contentType == "" || !strings.HasPrefix(contentType, "image/") {
		return "image/png"
	}
	return contentType
}

// BuildResultImageName generates a result image filename from a base filename.
func BuildResultImageName(fileName string) string {
	fileName = strings.TrimSpace(fileName)
	if fileName == "" {
		return "result.png"
	}
	ext := filepath.Ext(fileName)
	base := strings.TrimSuffix(fileName, ext)
	if ext == "" {
		ext = ".png"
	}
	return base + "-result" + ext
}
