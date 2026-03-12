// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// VideoShot is the golang structure of table video_shot for DAO operations like Where/Data.
type VideoShot struct {
	g.Meta           `orm:"table:video_shot, do:true"`
	Id               any         // 主键ID
	ShotNo           any         // 镜头编号
	ProjectNo        any         // 所属项目编号
	Name             any         // 镜头名称
	FrameMs          any         // 镜头起始时间(毫秒)
	DurationMs       any         // 镜头持续时长(毫秒)
	CharacterNo      any         // 关联角色编号
	SceneNo          any         // 关联场景编号
	Lens             any         // 镜头类型: wide, medium, close_up
	CameraMovement   any         // 机位运动描述
	Prompt           any         // 镜头画面提示词
	Narration        any         // 旁白/文案
	SnapshotStatus   any         // 快照状态: idle/pending/succeeded/failed
	SnapshotImageUrl any         // 生成的快照图片地址
	SnapshotTaskId   any         // 快照任务ID
	SortOrder        any         // 排序值
	CreatedAt        *gtime.Time // 创建时间
	UpdatedAt        *gtime.Time // 更新时间
	DeletedAt        *gtime.Time // 删除时间
}
