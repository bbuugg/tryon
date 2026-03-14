package video

import (
	"context"
	v1 "server/api/video/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) ProjectList(ctx context.Context, req *v1.ProjectListReq) (res *v1.ProjectListRes, err error) {
	list, err := service.Video().ProjectList(ctx, dto.VideoProjectListInput{
		UserId: authctx.GetUserUuid(ctx),
	})
	if err != nil {
		return nil, err
	}

	res = &v1.ProjectListRes{
		List: make([]*v1.VideoProjectDTO, 0, len(list)),
	}
	for _, item := range list {
		res.List = append(res.List, &v1.VideoProjectDTO{
			ProjectNo:       item.ProjectNo,
			Name:            item.Name,
			Description:     item.Description,
			Status:          item.Status,
			AspectRatio:     item.AspectRatio,
			TotalDurationMs: item.TotalDurationMs,
			CoverImageUrl:   item.CoverImageUrl,
		})
	}
	return res, nil
}
