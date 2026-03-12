package video

import (
	"context"
	"server/api/video/v1"
	"server/internal/service"
)

func (c *ControllerV1) CharacterDelete(ctx context.Context, req *v1.CharacterDeleteReq) (res *v1.CharacterDeleteRes, err error) {
	err = service.Video().AssetDelete(ctx, "character", req.CharacterNo)
	return nil, err
}
