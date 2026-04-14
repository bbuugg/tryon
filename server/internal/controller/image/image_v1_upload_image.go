package image

import (
	"context"

	v1 "server/api/image/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) UploadImage(ctx context.Context, req *v1.UploadImageReq) (res *v1.UploadImageRes, err error) {
	isPublic := 1
	if req.IsPublic == 0 {
		isPublic = 0
	}
	out, err := service.Image().UploadImage(ctx, dto.UserImageUploadInput{
		UserId:      authctx.GetUserUuid(ctx),
		ImageType:   req.ImageType,
		Title:       req.Title,
		Description: req.Description,
		IsPublic:    isPublic,
		PointsCost:  req.PointsCost,
	})
	if err != nil {
		return nil, err
	}
	return &v1.UploadImageRes{
		ImageNo:    out.ImageNo,
		ImageType:  out.ImageType,
		Title:      out.Title,
		FileName:   out.FileName,
		FileUrl:    out.FileUrl,
		IsPublic:   out.IsPublic,
		PointsCost: out.PointsCost,
	}, nil
}
