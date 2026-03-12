// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// VideoScene is the golang structure for table video_scene.
type VideoScene struct {
	Id            uint64      `json:"id"            orm:"id"              description:"主键ID"`    // 主键ID
	SceneNo       string      `json:"sceneNo"       orm:"scene_no"        description:"场景编号"`    // 场景编号
	UserId        string      `json:"userId"        orm:"user_id"         description:"用户 UUID"` // 用户 UUID
	ProjectNo     string      `json:"projectNo"     orm:"project_no"      description:"所属项目编号"`  // 所属项目编号
	Name          string      `json:"name"          orm:"name"            description:"场景名称"`    // 场景名称
	Description   string      `json:"description"   orm:"description"     description:"场景详细描述"`  // 场景详细描述
	CoverImageUrl string      `json:"coverImageUrl" orm:"cover_image_url" description:"封面图地址"`   // 封面图地址
	Prompt        string      `json:"prompt"        orm:"prompt"          description:"场景提示词"`   // 场景提示词
	Tags          string      `json:"tags"          orm:"tags"            description:"标签，逗号分隔"` // 标签，逗号分隔
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"      description:"创建时间"`    // 创建时间
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"      description:"更新时间"`    // 更新时间
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"      description:"删除时间"`    // 删除时间
}
