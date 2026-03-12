package video

import (
	"context"
	v1 "server/api/video/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) ProjectSave(ctx context.Context, req *v1.ProjectSaveReq) (res *v1.ProjectSaveRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	
	shots := make([]*dto.VideoShotInput, 0, len(req.Shots))
	for _, s := range req.Shots {
		shots = append(shots, &dto.VideoShotInput{
			ShotId:         s.ShotId,
			Name:           s.Name,
			FrameMs:        s.FrameMs,
			DurationMs:     s.DurationMs,
			CharacterNo:    s.CharacterNo,
			SceneNo:        s.SceneNo,
			Lens:           s.Lens,
			CameraMovement: s.CameraMovement,
			Prompt:         s.Prompt,
			Narration:      s.Narration,
		})
	}

	out, err := service.Video().ProjectSave(ctx, dto.VideoProjectSaveInput{
		UserId:      userUuid,
		ProjectNo:   req.ProjectNo,
		Name:        req.Name,
		Description: req.Description,
		AspectRatio: req.AspectRatio,
		Shots:       shots,
	})
	if err != nil {
		return nil, err
	}

	resShots := make([]*v1.VideoShotDTO, 0, len(out.Shots))
	for _, s := range out.Shots {
		resShots = append(resShots, &v1.VideoShotDTO{
			ShotId:           s.ShotId,
			Name:             s.Name,
			FrameMs:          s.FrameMs,
			DurationMs:       s.DurationMs,
			CharacterNo:      s.CharacterNo,
			SceneNo:          s.SceneNo,
			Lens:             s.Lens,
			CameraMovement:   s.CameraMovement,
			Prompt:           s.Prompt,
			Narration:        s.Narration,
			SnapshotStatus:   s.SnapshotStatus,
			SnapshotImageUrl: s.SnapshotImageUrl,
		})
	}

	return &v1.ProjectSaveRes{
		VideoProjectDTO: &v1.VideoProjectDTO{
			ProjectNo:       out.ProjectNo,
			Name:            out.Name,
			Description:     out.Description,
			Status:          out.Status,
			AspectRatio:     out.AspectRatio,
			TotalDurationMs: out.TotalDurationMs,
			CoverImageUrl:   out.CoverImageUrl,
			Shots:           resShots,
		},
	}, nil
}
