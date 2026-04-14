// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// VideoProject is the golang structure of table video_project for DAO operations like Where/Data.
type VideoProject struct {
	g.Meta          `orm:"table:video_project, do:true"`
	Id              any         // 主键ID
	ProjectNo       any         // 项目编号
	UserId          any         // 用户 UUID
	Name            any         // 项目名称
	Description     any         // 项目描述
	AspectRatio     any         // 画幅比例: 16:9, 9:16, 1:1
	Status          any         // 状态：draft/rendering/completed/failed
	TotalDurationMs any         // 总时长(毫秒)
	CoverImageUrl   any         // 项目封面
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
	DeletedAt       *gtime.Time // 删除时间
}
