package tryon

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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