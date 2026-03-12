package image

import (
	"context"

	v1 "server/api/image/v1"
	"server/internal/dto"
	"server/internal/service"
)

func (c *ControllerV1) ListPublicImages(ctx context.Context, req *v1.ListPublicImagesReq) (res *v1.ListPublicImagesRes, err error) {
	out, err := service.Image().ListPublicImages(ctx, dto.UserImageListInput{
		ImageType: req.ImageType,
		Page:      req.Page,
		PageSize:  req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListPublicImagesRes{
		List:  buildImageDTOs(out.List),
		Total: out.Total,
		Page:  out.Page,
	}, nil
}
