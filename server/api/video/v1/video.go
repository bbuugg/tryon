package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

// CharacterList
type CharacterListReq struct {
	g.Meta    `path:"/api/video/character/list" tags:"Video" method:"get" summary:"获取视频角色列表"`
	ProjectNo string `json:"projectNo" v:"required#项目编号不能为空" dc:"项目编号"`
}

type CharacterListRes struct {
	List []*VideoAssetDTO `json:"list"`
}

// SceneList
type SceneListReq struct {
	g.Meta    `path:"/api/video/scene/list" tags:"Video" method:"get" summary:"获取视频场景列表"`
	ProjectNo string `json:"projectNo" v:"required#项目编号不能为空" dc:"项目编号"`
}

type SceneListRes struct {
	List []*VideoAssetDTO `json:"list"`
}

// ProjectDetail
type ProjectDetailReq struct {
	g.Meta    `path:"/api/video/project/detail" tags:"Video" method:"get" summary:"获取视频项目详情"`
	ProjectNo string `json:"projectNo" v:"required#项目编号不能为空" dc:"项目编号"`
}

type ProjectDetailRes struct {
	*VideoProjectDTO
}

// ProjectSave
type ProjectSaveReq struct {
	g.Meta      `path:"/api/video/project/save" tags:"Video" method:"post" summary:"保存视频项目"`
	ProjectNo   string          `json:"projectNo" dc:"项目编号，新增时不传"`
	Name        string          `json:"name" v:"required#项目名称不能为空" dc:"项目名称"`
	Description string          `json:"description" dc:"项目描述"`
	AspectRatio string          `json:"aspectRatio" v:"required|in:16:9,9:16,1:1#画幅比例不能为空|非法的画幅比例" dc:"画幅比例"`
	Shots       []*VideoShotDTO `json:"shots" dc:"镜头列表（可选）"`
}

type ProjectSaveRes struct {
	*VideoProjectDTO
}

// ProjectCreate
type ProjectCreateReq struct {
	g.Meta      `path:"/api/video/project/create" tags:"Video" method:"post" summary:"创建视频项目"`
	Name        string `json:"name" v:"required#项目名称不能为空" dc:"项目名称"`
	AspectRatio string `json:"aspectRatio" v:"required|in:16:9,9:16,1:1#画幅比例不能为空|非法的画幅比例" dc:"画幅比例"`
}

type ProjectCreateRes struct {
	*VideoProjectDTO
}

// ShotSnapshotCreate
type ShotSnapshotCreateReq struct {
	g.Meta         `path:"/api/video/shot/snapshot/create" tags:"Video" method:"post" summary:"创建镜头快照"`
	ProjectNo      string `json:"projectNo" dc:"项目编号"`
	ShotId         string `json:"shotId" v:"required#镜头ID不能为空" dc:"前端生成的镜头ID"`
	CharacterNo    string `json:"characterNo" v:"required#角色编号不能为空" dc:"角色编号"`
	SceneNo        string `json:"sceneNo" v:"required#场景编号不能为空" dc:"场景编号"`
	Prompt         string `json:"prompt" dc:"镜头提示词"`
	Narration      string `json:"narration" dc:"文案旁白"`
	Lens           string `json:"lens" dc:"镜头类型: wide, medium, close_up"`
	CameraMovement string `json:"cameraMovement" dc:"机位运动描述"`
}

type ShotSnapshotCreateRes struct {
	ShotId           string `json:"shotId"`
	SnapshotStatus   string `json:"snapshotStatus"`
	SnapshotImageUrl string `json:"snapshotImageUrl"`
}

// ShotCreate
type ShotCreateReq struct {
	g.Meta         `path:"/api/video/shot/create" tags:"Video" method:"post" summary:"创建镜头"`
	ProjectNo      string `json:"projectNo" v:"required#项目编号不能为空" dc:"项目编号"`
	ShotId         string `json:"shotId" dc:"镜头ID，不传则后端生成"`
	Name           string `json:"name" dc:"镜头名称"`
	FrameMs        int    `json:"frameMs" dc:"镜头起始时间(毫秒)"`
	DurationMs     int    `json:"durationMs" dc:"镜头持续时长(毫秒)"`
	CharacterNo    string `json:"characterNo" dc:"角色编号"`
	SceneNo        string `json:"sceneNo" dc:"场景编号"`
	Lens           string `json:"lens" dc:"镜头类型: wide, medium, close_up"`
	CameraMovement string `json:"cameraMovement" dc:"机位运动描述"`
	Prompt         string `json:"prompt" dc:"镜头提示词"`
	Narration      string `json:"narration" dc:"文案旁白"`
}

type ShotCreateRes struct {
	*VideoShotDTO
}

// ShotUpdate
type ShotUpdateReq struct {
	g.Meta         `path:"/api/video/shot/update" tags:"Video" method:"post" summary:"更新镜头"`
	ShotId         string `json:"shotId" v:"required#镜头ID不能为空" dc:"镜头ID"`
	Name           string `json:"name" dc:"镜头名称"`
	FrameMs        int    `json:"frameMs" dc:"镜头起始时间(毫秒)"`
	DurationMs     int    `json:"durationMs" dc:"镜头持续时长(毫秒)"`
	CharacterNo    string `json:"characterNo" dc:"角色编号"`
	SceneNo        string `json:"sceneNo" dc:"场景编号"`
	Lens           string `json:"lens" dc:"镜头类型: wide, medium, close_up"`
	CameraMovement string `json:"cameraMovement" dc:"机位运动描述"`
	Prompt         string `json:"prompt" dc:"镜头提示词"`
	Narration      string `json:"narration" dc:"文案旁白"`
}

type ShotUpdateRes struct {
	*VideoShotDTO
}

// ShotDelete
type ShotDeleteReq struct {
	g.Meta    `path:"/api/video/shot/delete" tags:"Video" method:"post" summary:"删除镜头"`
	ProjectNo string `json:"projectNo" v:"required#项目编号不能为空" dc:"项目编号"`
	ShotId    string `json:"shotId" v:"required#镜头ID不能为空" dc:"镜头ID"`
}

type ShotDeleteRes struct {
}

// ProjectList
type ProjectListReq struct {
	g.Meta `path:"/api/video/project/list" tags:"Video" method:"get" summary:"获取视频项目列表"`
}

type ProjectListRes struct {
	List []*VideoProjectDTO `json:"list"`
}

// ProjectDelete
type ProjectDeleteReq struct {
	g.Meta    `path:"/api/video/project/delete" tags:"Video" method:"post" summary:"删除视频项目"`
	ProjectNo string `json:"projectNo" v:"required#项目编号不能为空" dc:"项目编号"`
}

type ProjectDeleteRes struct {
}

// CharacterSave
type CharacterSaveReq struct {
	g.Meta      `path:"/api/video/character/save" tags:"Video" method:"post" summary:"保存视频角色"`
	ProjectNo   string   `json:"projectNo" v:"required#项目编号不能为空" dc:"项目编号"`
	CharacterNo string   `json:"characterNo" dc:"角色编号，不传为新增"`
	Name        string   `json:"name" v:"required#名称不能为空" dc:"角色名称"`
	Description string   `json:"description" dc:"描述"`
	CoverImage  string   `json:"coverImage" dc:"封面图地址"`
	Prompt      string   `json:"prompt" dc:"提示词"`
	Tags        []string `json:"tags" dc:"标签"`
}

type CharacterSaveRes struct {
	*VideoAssetDTO
}

// CharacterDelete
type CharacterDeleteReq struct {
	g.Meta      `path:"/api/video/character/delete" tags:"Video" method:"post" summary:"删除视频角色"`
	ProjectNo   string `json:"projectNo" v:"required#项目编号不能为空" dc:"项目编号"`
	CharacterNo string `json:"characterNo" v:"required#角色编号不能为空" dc:"角色编号"`
}

type CharacterDeleteRes struct {
}

// SceneSave
type SceneSaveReq struct {
	g.Meta      `path:"/api/video/scene/save" tags:"Video" method:"post" summary:"保存视频场景"`
	ProjectNo   string   `json:"projectNo" v:"required#项目编号不能为空" dc:"项目编号"`
	SceneNo     string   `json:"sceneNo" dc:"场景编号，不传为新增"`
	Name        string   `json:"name" v:"required#名称不能为空" dc:"场景名称"`
	Description string   `json:"description" dc:"描述"`
	CoverImage  string   `json:"coverImage" dc:"封面图地址"`
	Prompt      string   `json:"prompt" dc:"提示词"`
	Tags        []string `json:"tags" dc:"标签"`
}

type SceneSaveRes struct {
	*VideoAssetDTO
}

// SceneDelete
type SceneDeleteReq struct {
	g.Meta    `path:"/api/video/scene/delete" tags:"Video" method:"post" summary:"删除视频场景"`
	ProjectNo string `json:"projectNo" v:"required#项目编号不能为空" dc:"项目编号"`
	SceneNo   string `json:"sceneNo" v:"required#场景编号不能为空" dc:"场景编号"`
}

type SceneDeleteRes struct {
}

// --- DTOs ---

type VideoAssetDTO struct {
	AssetNo       string   `json:"assetNo"`
	ProjectNo     string   `json:"projectNo"`
	Name          string   `json:"name"`
	CoverImageUrl string   `json:"coverImageUrl"`
	Prompt        string   `json:"prompt"`
	Tags          []string `json:"tags"`
}

type VideoShotDTO struct {
	ShotId           string `json:"shotId"`
	Name             string `json:"name"`
	FrameMs          int    `json:"frameMs"`
	DurationMs       int    `json:"durationMs"`
	CharacterNo      string `json:"characterNo"`
	SceneNo          string `json:"sceneNo"`
	Lens             string `json:"lens"`
	CameraMovement   string `json:"cameraMovement"`
	Prompt           string `json:"prompt"`
	Narration        string `json:"narration"`
	SnapshotStatus   string `json:"snapshotStatus"`
	SnapshotImageUrl string `json:"snapshotImageUrl"`
}

type VideoProjectDTO struct {
	ProjectNo       string          `json:"projectNo"`
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	Status          string          `json:"status"`
	AspectRatio     string          `json:"aspectRatio"`
	TotalDurationMs int             `json:"totalDurationMs"`
	CoverImageUrl   string          `json:"coverImageUrl"`
	Shots           []*VideoShotDTO `json:"shots"`
}
