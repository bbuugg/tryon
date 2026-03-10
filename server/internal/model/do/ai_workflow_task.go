// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflowTask is the golang structure of table ai_workflow_task for DAO operations like Where/Data.
type AiWorkflowTask struct {
	g.Meta               `orm:"table:ai_workflow_task, do:true"`
	Id                   any         // 主键ID
	TaskNo               any         // 工作流任务编号
	UserId               any         // 用户 UUID
	Status               any         // 工作流任务状态：pending/processing/succeeded/failed
	TryOnTaskNo          any         // 关联试衣任务编号
	Prompt               any         // 工作流主提示词
	ProviderKey          any         // 服务商标识
	ModelKey             any         // 模型标识
	GarmentType          any         // 服装类型
	FitPriority          any         // 试衣优先策略
	Strength             any         // 服装保留强度，范围0-100
	ModelImageName       any         // 模特图文件名
	ModelImageUrl        any         // 模特图地址
	GarmentImageName     any         // 服饰图文件名
	GarmentImageUrl      any         // 服饰图地址
	WorkflowSnapshotJson any         // 工作流快照JSON
	CompiledPlanJson     any         // 执行计划JSON
	IsPublic             any         // 是否公开分享：0否/1是
	CreatedAt            *gtime.Time // 创建时间
	UpdatedAt            *gtime.Time // 更新时间
	DeletedAt            *gtime.Time // 删除时间
}
