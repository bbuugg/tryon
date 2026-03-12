// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiTask is the golang structure of table ai_task for DAO operations like Where/Data.
type AiTask struct {
	g.Meta      `orm:"table:ai_task, do:true"`
	Id          any         // 主键ID
	TaskNo      any         // 任务编号
	UserId      any         // 用户 UUID
	TaskType    any         // 任务类型: image_tryon, video_snapshot, etc.
	Status      any         // 任务状态：pending/processing/succeeded/failed
	ProviderKey any         // 服务商标识
	ModelKey    any         // 模型标识
	ParamsJson  any         // 输入参数JSON
	ResultJson  any         // 输出结果JSON
	FailReason  any         // 失败原因
	FinishedAt  *gtime.Time // 完成时间
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	DeletedAt   *gtime.Time // 删除时间
}
