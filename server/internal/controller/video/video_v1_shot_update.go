package video

import (
	"context"
	v1 "server/api/video/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) ShotUpdate(ctx context.Context, req *v1.ShotUpdateReq) (res *v1.ShotUpdateRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)

	out, err := service.Video().ShotUpdate(ctx, dto.VideoShotUpdateInput{
		UserId:         userUuid,
		ShotId:         req.ShotId,
		Name:           req.Name,
		FrameMs:        req.FrameMs,
		DurationMs:     req.DurationMs,
		CharacterNo:    req.CharacterNo,
		SceneNo:        req.SceneNo,
		Lens:           req.Lens,
		CameraMovement: req.CameraMovement,
		Prompt:         req.Prompt,
		Narration:      req.Narration,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ShotUpdateRes{
		VideoShotDTO: &v1.VideoShotDTO{
			ShotId:           out.ShotId,
			Name:             out.Name,
			FrameMs:          out.FrameMs,
			DurationMs:       out.DurationMs,
			CharacterNo:      out.CharacterNo,
			SceneNo:          out.SceneNo,
			Lens:             out.Lens,
			CameraMovement:   out.CameraMovement,
			Prompt:           out.Prompt,
			Narration:        out.Narration,
			SnapshotStatus:   out.SnapshotStatus,
			SnapshotImageUrl: out.SnapshotImageUrl,
		},
	}, nil
}
