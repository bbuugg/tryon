package video

import (
	"context"
	v1 "server/api/video/v1"
	"server/internal/dto"
	"server/internal/service"
)

func (c *ControllerV1) SceneList(ctx context.Context, req *v1.SceneListReq) (res *v1.SceneListRes, err error) {
	out, err := service.Video().SceneList(ctx, dto.VideoAssetInput{
		ProjectNo: req.ProjectNo,
	})
	if err != nil {
		return nil, err
	}

	list := make([]*v1.VideoAssetDTO, 0, len(out))
	for _, item := range out {
		list = append(list, &v1.VideoAssetDTO{
			AssetNo:       item.AssetNo,
			ProjectNo:     item.ProjectNo,
			Name:          item.Name,
			CoverImageUrl: item.CoverImageUrl,
			Prompt:        item.Prompt,
			Tags:          item.Tags,
		})
	}

	return &v1.SceneListRes{List: list}, nil
}
