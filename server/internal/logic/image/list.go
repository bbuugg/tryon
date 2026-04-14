package image

import (
	"context"
	"path/filepath"
	"server/internal/dao"
	"server/internal/dto"
	"server/internal/model/entity"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func validateImageUpload(file *ghttp.UploadFile) error {
	if file == nil {
		return gerror.New("上传文件不能为空")
	}
	if file.Size > 10*1024*1024 {
		return gerror.New("图片大小不能超过10MB")
	}
	contentType := strings.ToLower(file.Header.Get("Content-Type"))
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

func (s *sImage) ListPublicImages(ctx context.Context, in dto.UserImageListInput) (out *dto.UserImageListOutput, err error) {
	col := dao.UserImage.Columns()
	m := dao.UserImage.Ctx(ctx).
		Where(col.IsPublic, 1).
		WhereNull(col.DeletedAt)
	if in.ImageType != "" {
		m = m.Where(col.ImageType, in.ImageType)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var list []*entity.UserImage
	err = m.OrderDesc(col.CreatedAt).Page(in.Page, in.PageSize).Scan(&list)
	if err != nil {
		return nil, err
	}
	return &dto.UserImageListOutput{
		List:  buildImageItems(list),
		Total: total,
		Page:  in.Page,
	}, nil
}

func (s *sImage) ListMyImages(ctx context.Context, in dto.UserImageListInput) (out *dto.UserImageListOutput, err error) {
	if in.UserId == "" {
		return nil, gerror.New("用户未登录")
	}
	col := dao.UserImage.Columns()
	m := dao.UserImage.Ctx(ctx).
		Where(col.UserId, in.UserId).
		WhereNull(col.DeletedAt)
	if in.ImageType != "" {
		m = m.Where(col.ImageType, in.ImageType)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var list []*entity.UserImage
	err = m.OrderDesc(col.CreatedAt).Page(in.Page, in.PageSize).Scan(&list)
	if err != nil {
		return nil, err
	}
	return &dto.UserImageListOutput{
		List:  buildImageItems(list),
		Total: total,
		Page:  in.Page,
	}, nil
}

func buildImageItems(list []*entity.UserImage) []*dto.UserImageItem {
	if list == nil {
		return []*dto.UserImageItem{}
	}
	items := make([]*dto.UserImageItem, 0, len(list))
	for _, v := range list {
		createdAt := ""
		if v.CreatedAt != nil {
			createdAt = v.CreatedAt.Format("Y-m-d H:i:s")
		}
		items = append(items, &dto.UserImageItem{
			ImageNo:     v.ImageNo,
			UserId:      v.UserId,
			ImageType:   v.ImageType,
			Title:       v.Title,
			Description: v.Description,
			FileName:    v.FileName,
			FileUrl:     v.FileUrl,
			IsPublic:    int(v.IsPublic),
			UseCount:    int(v.UseCount),
			PointsCost:  int(v.PointsCost),
			CreatedAt:   createdAt,
		})
	}
	return items
}

func (s *sImage) ListImages(ctx context.Context, in dto.UserImageListInput) (out *dto.UserImageListOutput, err error) {
	_ = g.Log()
	if in.OnlyMine {
		return s.ListMyImages(ctx, in)
	}
	return s.ListPublicImages(ctx, in)
}
