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
	ProjectCreate(ctx context.Context, req *v1.ProjectCreateReq) (res *v1.ProjectCreateRes, err error)
	ShotSnapshotCreate(ctx context.Context, req *v1.ShotSnapshotCreateReq) (res *v1.ShotSnapshotCreateRes, err error)
	ShotCreate(ctx context.Context, req *v1.ShotCreateReq) (res *v1.ShotCreateRes, err error)
	ShotUpdate(ctx context.Context, req *v1.ShotUpdateReq) (res *v1.ShotUpdateRes, err error)
	ShotDelete(ctx context.Context, req *v1.ShotDeleteReq) (res *v1.ShotDeleteRes, err error)
	ProjectList(ctx context.Context, req *v1.ProjectListReq) (res *v1.ProjectListRes, err error)
	ProjectDelete(ctx context.Context, req *v1.ProjectDeleteReq) (res *v1.ProjectDeleteRes, err error)
	CharacterSave(ctx context.Context, req *v1.CharacterSaveReq) (res *v1.CharacterSaveRes, err error)
	CharacterDelete(ctx context.Context, req *v1.CharacterDeleteReq) (res *v1.CharacterDeleteRes, err error)
	SceneSave(ctx context.Context, req *v1.SceneSaveReq) (res *v1.SceneSaveRes, err error)
	SceneDelete(ctx context.Context, req *v1.SceneDeleteReq) (res *v1.SceneDeleteRes, err error)
}
