// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflowDefinitionTask is the golang structure for table ai_workflow_definition_task.
type AiWorkflowDefinitionTask struct {
	Id                uint64      `json:"id"                orm:"id"                  description:"主键ID"`       // 主键ID
	WorkflowId        uint64      `json:"workflowId"        orm:"workflow_id"         description:"工作流ID"`      // 工作流ID
	TaskKey           string      `json:"taskKey"           orm:"task_key"            description:"任务键，对应节点ID"` // 任务键，对应节点ID
	TaskName          string      `json:"taskName"          orm:"task_name"           description:"任务名称"`       // 任务名称
	Binding           string      `json:"binding"           orm:"binding"             description:"任务绑定标识"`     // 任务绑定标识
	TaskType          string      `json:"taskType"          orm:"task_type"           description:"任务类型"`       // 任务类型
	SortOrder         int         `json:"sortOrder"         orm:"sort_order"          description:"排序值"`        // 排序值
	ConfigJson        string      `json:"configJson"        orm:"config_json"         description:"可公开配置JSON"`  // 可公开配置JSON
	PrivateConfigJson string      `json:"privateConfigJson" orm:"private_config_json" description:"私有配置JSON"`   // 私有配置JSON
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          description:"创建时间"`       // 创建时间
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"          description:"更新时间"`       // 更新时间
	DeletedAt         *gtime.Time `json:"deletedAt"         orm:"deleted_at"          description:"删除时间"`       // 删除时间
}
