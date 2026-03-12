package image

import (
	"context"

	v1 "server/api/image/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) ListMyImages(ctx context.Context, req *v1.ListMyImagesReq) (res *v1.ListMyImagesRes, err error) {
	out, err := service.Image().ListMyImages(ctx, dto.UserImageListInput{
		UserId:    authctx.GetUserUuid(ctx),
		ImageType: req.ImageType,
		OnlyMine:  true,
		Page:      req.Page,
		PageSize:  req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListMyImagesRes{
		List:  buildImageDTOs(out.List),
		Total: out.Total,
		Page:  out.Page,
	}, nil
}
