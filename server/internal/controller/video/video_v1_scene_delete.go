package video

import (
	"context"
	"server/api/video/v1"
	"server/internal/service"
)

func (c *ControllerV1) SceneDelete(ctx context.Context, req *v1.SceneDeleteReq) (res *v1.SceneDeleteRes, err error) {
	err = service.Video().AssetDelete(ctx, "scene", req.SceneNo)
	return nil, err
}
