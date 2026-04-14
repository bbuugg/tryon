// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflowRunTask is the golang structure of table ai_workflow_run_task for DAO operations like Where/Data.
type AiWorkflowRunTask struct {
	g.Meta                  `orm:"table:ai_workflow_run_task, do:true"`
	Id                      any         // 主键ID
	RunId                   any         // 运行ID
	WorkflowId              any         // 工作流ID
	TaskKey                 any         // 任务键
	TaskName                any         // 任务名称
	Binding                 any         // 任务绑定标识
	TaskType                any         // 任务类型
	Status                  any         // 运行任务状态：pending/processing/succeeded/failed
	SortOrder               any         // 排序值
	PredecessorTaskKeysJson any         // 前置任务键JSON
	SuccessorTaskKeysJson   any         // 后置任务键JSON
	ConfigJson              any         // 可公开配置JSON
	PrivateConfigJson       any         // 私有配置JSON
	TryOnTaskNo             any         // 关联试衣任务编号
	FinishedAt              *gtime.Time // 完成时间
	CreatedAt               *gtime.Time // 创建时间
	UpdatedAt               *gtime.Time // 更新时间
	DeletedAt               *gtime.Time // 删除时间
}
