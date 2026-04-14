package image

import (
	"context"

	v1 "server/api/image/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) UpdateMyImage(ctx context.Context, req *v1.UpdateMyImageReq) (res *v1.UpdateMyImageRes, err error) {
	_, err = service.Image().UpdateMyImage(ctx, dto.UserImageUpdateInput{
		UserId:      authctx.GetUserUuid(ctx),
		ImageNo:     req.ImageNo,
		Title:       req.Title,
		Description: req.Description,
		IsPublic:    req.IsPublic,
		PointsCost:  req.PointsCost,
	})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateMyImageRes{}, nil
}
