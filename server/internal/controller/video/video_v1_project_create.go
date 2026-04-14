package video

import (
	"context"
	v1 "server/api/video/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) ProjectCreate(ctx context.Context, req *v1.ProjectCreateReq) (res *v1.ProjectCreateRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	
	out, err := service.Video().ProjectCreate(ctx, dto.VideoProjectCreateInput{
		UserId:      userUuid,
		Name:        req.Name,
		AspectRatio: req.AspectRatio,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ProjectCreateRes{
		VideoProjectDTO: &v1.VideoProjectDTO{
			ProjectNo:       out.ProjectNo,
			Name:            out.Name,
			Description:     out.Description,
			Status:          out.Status,
			AspectRatio:     out.AspectRatio,
			TotalDurationMs: out.TotalDurationMs,
			CoverImageUrl:   out.CoverImageUrl,
			Shots:           []*v1.VideoShotDTO{},
		},
	}, nil
}
