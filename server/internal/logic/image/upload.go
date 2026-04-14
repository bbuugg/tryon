package image

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"server/internal/dao"
	"server/internal/dto"
	"server/internal/model/do"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

func (s *sImage) UploadImage(ctx context.Context, in dto.UserImageUploadInput) (out *dto.UserImageUploadOutput, err error) {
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

	uploadRoot := strings.TrimRight(g.Cfg().MustGet(ctx, "app.uploadDir", "resource/public/uploads").String(), "\\/")
	datePath := gtime.Now().Format("Ymd")
	saveDir := filepath.Join(uploadRoot, datePath)
	if err = os.MkdirAll(saveDir, 0o755); err != nil {
		return nil, gerror.Wrap(err, "创建上传目录失败")
	}

	savedName, err := file.Save(saveDir, true)
	if err != nil {
		return nil, gerror.Wrap(err, "保存上传文件失败")
	}

	urlPrefix := "/" + strings.Trim(strings.ReplaceAll(g.Cfg().MustGet(ctx, "app.uploadUrlPrefix", "/uploads").String(), "\\", "/"), "/")
	fileURL := fmt.Sprintf("%s/%s/%s", urlPrefix, datePath, savedName)

	isPublic := 1
	if in.IsPublic == 0 {
		isPublic = 0
	}

	imageNo := guid.S()
	pointsCost := in.PointsCost
	if pointsCost < 0 {
		pointsCost = 0
	}

	_, err = dao.UserImage.Ctx(ctx).Insert(&do.UserImage{
		ImageNo:     imageNo,
		UserId:      in.UserId,
		ImageType:   in.ImageType,
		Title:       in.Title,
		Description: in.Description,
		FileName:    savedName,
		FileUrl:     fileURL,
		IsPublic:    isPublic,
		PointsCost:  pointsCost,
	})
	if err != nil {
		return nil, gerror.Wrap(err, "保存图片记录失败")
	}

	return &dto.UserImageUploadOutput{
		ImageNo:    imageNo,
		ImageType:  in.ImageType,
		Title:      in.Title,
		FileName:   savedName,
		FileUrl:    fileURL,
		IsPublic:   isPublic,
		PointsCost: pointsCost,
	}, nil
}
