// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// VideoProject is the golang structure for table video_project.
type VideoProject struct {
	Id              uint64      `json:"id"              orm:"id"                description:"主键ID"`                                // 主键ID
	ProjectNo       string      `json:"projectNo"       orm:"project_no"        description:"项目编号"`                                // 项目编号
	UserId          string      `json:"userId"          orm:"user_id"           description:"用户 UUID"`                             // 用户 UUID
	Name            string      `json:"name"            orm:"name"              description:"项目名称"`                                // 项目名称
	Description     string      `json:"description"     orm:"description"       description:"项目描述"`                                // 项目描述
	AspectRatio     string      `json:"aspectRatio"     orm:"aspect_ratio"      description:"画幅比例: 16:9, 9:16, 1:1"`               // 画幅比例: 16:9, 9:16, 1:1
	Status          string      `json:"status"          orm:"status"            description:"状态：draft/rendering/completed/failed"` // 状态：draft/rendering/completed/failed
	TotalDurationMs uint        `json:"totalDurationMs" orm:"total_duration_ms" description:"总时长(毫秒)"`                             // 总时长(毫秒)
	CoverImageUrl   string      `json:"coverImageUrl"   orm:"cover_image_url"   description:"项目封面"`                                // 项目封面
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"        description:"创建时间"`                                // 创建时间
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"        description:"更新时间"`                                // 更新时间
	DeletedAt       *gtime.Time `json:"deletedAt"       orm:"deleted_at"        description:"删除时间"`                                // 删除时间
}
