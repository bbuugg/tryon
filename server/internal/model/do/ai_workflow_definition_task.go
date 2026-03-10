// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflowDefinitionTask is the golang structure of table ai_workflow_definition_task for DAO operations like Where/Data.
type AiWorkflowDefinitionTask struct {
	g.Meta            `orm:"table:ai_workflow_definition_task, do:true"`
	Id                any         // 主键ID
	WorkflowId        any         // 工作流ID
	TaskKey           any         // 任务键，对应节点ID
	TaskName          any         // 任务名称
	Binding           any         // 任务绑定标识
	TaskType          any         // 任务类型
	SortOrder         any         // 排序值
	ConfigJson        any         // 可公开配置JSON
	PrivateConfigJson any         // 私有配置JSON
	CreatedAt         *gtime.Time // 创建时间
	UpdatedAt         *gtime.Time // 更新时间
	DeletedAt         *gtime.Time // 删除时间
}
