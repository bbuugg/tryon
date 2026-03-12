// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package video

import (
	"context"

	"server/api/video/v1"
)

type IVideoV1 interface {
	CharacterList(ctx context.Context, req *v1.CharacterListReq) (res *v1.CharacterListRes, err error)
	SceneList(ctx context.Context, req *v1.SceneListReq) (res *v1.SceneListRes, err error)
	ProjectDetail(ctx context.Context, req *v1.ProjectDetailReq) (res *v1.ProjectDetailRes, err error)
	ProjectSave(ctx context.Context, req *v1.ProjectSaveReq) (res *v1.ProjectSaveRes, err error)
	ShotSnapshotCreate(ctx context.Context, req *v1.ShotSnapshotCreateReq) (res *v1.ShotSnapshotCreateRes, err error)
}
