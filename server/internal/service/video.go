package service

import (
	"context"
	"server/internal/dto"
)

type IVideo interface {
	CharacterList(ctx context.Context, in dto.VideoAssetInput) (out []*dto.VideoAssetOutput, err error)
	SceneList(ctx context.Context, in dto.VideoAssetInput) (out []*dto.VideoAssetOutput, err error)
	ProjectDetail(ctx context.Context, projectNo string) (out *dto.VideoProjectOutput, err error)
	ProjectSave(ctx context.Context, in dto.VideoProjectSaveInput) (out *dto.VideoProjectOutput, err error)
	ShotSnapshotCreate(ctx context.Context, in dto.VideoSnapshotCreateInput) (out *dto.VideoSnapshotCreateOutput, err error)
}

var localVideo IVideo

func Video() IVideo {
	if localVideo == nil {
		panic("implement not found for interface IVideo, forgot register?")
	}
	return localVideo
}

func RegisterVideo(i IVideo) {
	localVideo = i
}
