// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// VideoScene is the golang structure of table video_scene for DAO operations like Where/Data.
type VideoScene struct {
	g.Meta        `orm:"table:video_scene, do:true"`
	Id            any         // 主键ID
	SceneNo       any         // 场景编号
	UserId        any         // 用户 UUID
	ProjectNo     any         // 所属项目编号
	Name          any         // 场景名称
	Description   any         // 场景详细描述
	CoverImageUrl any         // 封面图地址
	Prompt        any         // 场景提示词
	Tags          any         // 标签，逗号分隔
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
	DeletedAt     *gtime.Time // 删除时间
}
