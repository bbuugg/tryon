package video

import (
	"context"
	"server/api/video/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) CharacterSave(ctx context.Context, req *v1.CharacterSaveReq) (res *v1.CharacterSaveRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	out, err := service.Video().AssetSave(ctx, dto.VideoAssetSaveInput{
		UserId:      userUuid,
		ProjectNo:   req.ProjectNo,
		AssetNo:     req.CharacterNo,
		Type:        "character",
		Name:        req.Name,
		Description: req.Description,
		CoverImage:  req.CoverImage,
		Prompt:      req.Prompt,
		Tags:        req.Tags,
	})
	if err != nil {
		return nil, err
	}

	res = &v1.CharacterSaveRes{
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
