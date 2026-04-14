package video

import (
	"context"
	"server/api/video/v1"
	"server/internal/service"
)

func (c *ControllerV1) ProjectDelete(ctx context.Context, req *v1.ProjectDeleteReq) (res *v1.ProjectDeleteRes, err error) {
	err = service.Video().ProjectDelete(ctx, req.ProjectNo)
	return nil, err
}
