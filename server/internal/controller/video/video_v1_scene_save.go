package video

import (
	"context"
	"server/api/video/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) SceneSave(ctx context.Context, req *v1.SceneSaveReq) (res *v1.SceneSaveRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	out, err := service.Video().AssetSave(ctx, dto.VideoAssetSaveInput{
		UserId:      userUuid,
		ProjectNo:   req.ProjectNo,
		AssetNo:     req.SceneNo,
		Type:        "scene",
		Name:        req.Name,
		Description: req.Description,
		CoverImage:  req.CoverImage,
		Prompt:      req.Prompt,
		Tags:        req.Tags,
	})
	if err != nil {
		return nil, err
	}

	res = &v1.SceneSaveRes{
		VideoAssetDTO: &v1.VideoAssetDTO{
			AssetNo:       out.AssetNo,
			ProjectNo:     out.ProjectNo,
			Name:          out.Name,
			CoverImageUrl: out.CoverImageUrl,
			Prompt:        out.Prompt,
			Tags:          out.Tags,
		},
	}
	return res, nil
}
