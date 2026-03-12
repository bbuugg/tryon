package video

import (
	"context"
	"server/api/video/v1"
	"server/internal/dto"
	"server/internal/service"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerV1) CharacterSave(ctx context.Context, req *v1.CharacterSaveReq) (res *v1.CharacterSaveRes, err error) {
	userId := ctx.Value("userId")
	out, err := service.Video().AssetSave(ctx, dto.VideoAssetSaveInput{
		UserId:      gconv.String(userId),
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
			Name:          out.Name,
			CoverImageUrl: out.CoverImageUrl,
			Prompt:        out.Prompt,
			Tags:          out.Tags,
		},
	}
	return res, nil
}
