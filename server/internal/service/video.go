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
	ProjectList(ctx context.Context, in dto.VideoProjectListInput) (out []*dto.VideoProjectOutput, err error)
	ProjectDelete(ctx context.Context, projectNo string) (err error)
	ProjectCreate(ctx context.Context, in dto.VideoProjectCreateInput) (out *dto.VideoProjectOutput, err error)
	AssetSave(ctx context.Context, in dto.VideoAssetSaveInput) (out *dto.VideoAssetOutput, err error)
	AssetDelete(ctx context.Context, assetType string, assetNo string) (err error)
	ShotCreate(ctx context.Context, in dto.VideoShotCreateInput) (out *dto.VideoShotOutput, err error)
	ShotUpdate(ctx context.Context, in dto.VideoShotUpdateInput) (out *dto.VideoShotOutput, err error)
	ShotDelete(ctx context.Context, in dto.VideoShotDeleteInput) (err error)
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
