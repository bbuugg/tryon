package video

import (
	"context"
	v1 "server/api/video/v1"
	"server/internal/service"
)

func (c *ControllerV1) ProjectDetail(ctx context.Context, req *v1.ProjectDetailReq) (res *v1.ProjectDetailRes, err error) {
	out, err := service.Video().ProjectDetail(ctx, req.ProjectNo)
	if err != nil {
		return nil, err
	}

	shots := make([]*v1.VideoShotDTO, 0, len(out.Shots))
	for _, s := range out.Shots {
		shots = append(shots, &v1.VideoShotDTO{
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

	return &v1.ProjectDetailRes{
		VideoProjectDTO: &v1.VideoProjectDTO{
			ProjectNo:       out.ProjectNo,
			Name:            out.Name,
			Description:     out.Description,
			Status:          out.Status,
			AspectRatio:     out.AspectRatio,
			TotalDurationMs: out.TotalDurationMs,
			CoverImageUrl:   out.CoverImageUrl,
			Shots:           shots,
		},
	}, nil
}
