// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// VideoShot is the golang structure for table video_shot.
type VideoShot struct {
	Id               uint64      `json:"id"               orm:"id"                 description:"主键ID"`                                // 主键ID
	ShotNo           string      `json:"shotNo"           orm:"shot_no"            description:"镜头编号"`                                // 镜头编号
	ProjectNo        string      `json:"projectNo"        orm:"project_no"         description:"所属项目编号"`                              // 所属项目编号
	Name             string      `json:"name"             orm:"name"               description:"镜头名称"`                                // 镜头名称
	FrameMs          uint        `json:"frameMs"          orm:"frame_ms"           description:"镜头起始时间(毫秒)"`                          // 镜头起始时间(毫秒)
	DurationMs       uint        `json:"durationMs"       orm:"duration_ms"        description:"镜头持续时长(毫秒)"`                          // 镜头持续时长(毫秒)
	CharacterNo      string      `json:"characterNo"      orm:"character_no"       description:"关联角色编号"`                              // 关联角色编号
	SceneNo          string      `json:"sceneNo"          orm:"scene_no"           description:"关联场景编号"`                              // 关联场景编号
	Lens             string      `json:"lens"             orm:"lens"               description:"镜头类型: wide, medium, close_up"`        // 镜头类型: wide, medium, close_up
	CameraMovement   string      `json:"cameraMovement"   orm:"camera_movement"    description:"机位运动描述"`                              // 机位运动描述
	Prompt           string      `json:"prompt"           orm:"prompt"             description:"镜头画面提示词"`                             // 镜头画面提示词
	Narration        string      `json:"narration"        orm:"narration"          description:"旁白/文案"`                               // 旁白/文案
	SnapshotStatus   string      `json:"snapshotStatus"   orm:"snapshot_status"    description:"快照状态: idle/pending/succeeded/failed"` // 快照状态: idle/pending/succeeded/failed
	SnapshotImageUrl string      `json:"snapshotImageUrl" orm:"snapshot_image_url" description:"生成的快照图片地址"`                           // 生成的快照图片地址
	SnapshotTaskId   string      `json:"snapshotTaskId"   orm:"snapshot_task_id"   description:"快照任务ID"`                              // 快照任务ID
	SortOrder        uint        `json:"sortOrder"        orm:"sort_order"         description:"排序值"`                                 // 排序值
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"         description:"创建时间"`                                // 创建时间
	UpdatedAt        *gtime.Time `json:"updatedAt"        orm:"updated_at"         description:"更新时间"`                                // 更新时间
	DeletedAt        *gtime.Time `json:"deletedAt"        orm:"deleted_at"         description:"删除时间"`                                // 删除时间
}
