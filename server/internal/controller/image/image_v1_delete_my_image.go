package image

import (
	"context"

	v1 "server/api/image/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) DeleteMyImage(ctx context.Context, req *v1.DeleteMyImageReq) (res *v1.DeleteMyImageRes, err error) {
	_, err = service.Image().DeleteMyImage(ctx, dto.UserImageDeleteInput{
		UserId:  authctx.GetUserUuid(ctx),
		ImageNo: req.ImageNo,
	})
	if err != nil {
		return nil, err
	}
	return &v1.DeleteMyImageRes{}, nil
}
