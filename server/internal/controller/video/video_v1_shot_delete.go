package video

import (
	"context"
	v1 "server/api/video/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) ShotDelete(ctx context.Context, req *v1.ShotDeleteReq) (res *v1.ShotDeleteRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	if err := service.Video().ShotDelete(ctx, dto.VideoShotDeleteInput{
		UserId:    userUuid,
		ProjectNo: req.ProjectNo,
		ShotId:    req.ShotId,
	}); err != nil {
		return nil, err
	}
	return &v1.ShotDeleteRes{}, nil
}
