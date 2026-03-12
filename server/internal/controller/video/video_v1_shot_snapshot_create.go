package video

import (
	"context"
	v1 "server/api/video/v1"
	"server/internal/dto"
	"server/internal/service"
	"server/utility/authctx"
)

func (c *ControllerV1) ShotSnapshotCreate(ctx context.Context, req *v1.ShotSnapshotCreateReq) (res *v1.ShotSnapshotCreateRes, err error) {
	userUuid := authctx.GetUserUuid(ctx)
	
	out, err := service.Video().ShotSnapshotCreate(ctx, dto.VideoSnapshotCreateInput{
		UserId:      userUuid,
		ProjectNo:   req.ProjectNo,
		ShotId:      req.ShotId,
		CharacterNo: req.CharacterNo,
		SceneNo:     req.SceneNo,
		Prompt:         req.Prompt,
		Narration:      req.Narration,
		Lens:           req.Lens,
		CameraMovement: req.CameraMovement,
	})
	if err != nil {
		return nil, err
	}

	return &v1.ShotSnapshotCreateRes{
		ShotId:           out.ShotId,
		SnapshotStatus:   out.SnapshotStatus,
		SnapshotImageUrl: out.SnapshotImageUrl,
	}, nil
}
