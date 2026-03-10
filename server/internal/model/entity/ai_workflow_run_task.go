// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflowRunTask is the golang structure for table ai_workflow_run_task.
type AiWorkflowRunTask struct {
	Id                      uint64      `json:"id"                      orm:"id"                         description:"主键ID"`                                       // 主键ID
	RunId                   uint64      `json:"runId"                   orm:"run_id"                     description:"运行ID"`                                       // 运行ID
	WorkflowId              uint64      `json:"workflowId"              orm:"workflow_id"                description:"工作流ID"`                                      // 工作流ID
	TaskKey                 string      `json:"taskKey"                 orm:"task_key"                   description:"任务键"`                                        // 任务键
	TaskName                string      `json:"taskName"                orm:"task_name"                  description:"任务名称"`                                       // 任务名称
	Binding                 string      `json:"binding"                 orm:"binding"                    description:"任务绑定标识"`                                     // 任务绑定标识
	TaskType                string      `json:"taskType"                orm:"task_type"                  description:"任务类型"`                                       // 任务类型
	Status                  string      `json:"status"                  orm:"status"                     description:"运行任务状态：pending/processing/succeeded/failed"` // 运行任务状态：pending/processing/succeeded/failed
	SortOrder               int         `json:"sortOrder"               orm:"sort_order"                 description:"排序值"`                                        // 排序值
	PredecessorTaskKeysJson string      `json:"predecessorTaskKeysJson" orm:"predecessor_task_keys_json" description:"前置任务键JSON"`                                  // 前置任务键JSON
	SuccessorTaskKeysJson   string      `json:"successorTaskKeysJson"   orm:"successor_task_keys_json"   description:"后置任务键JSON"`                                  // 后置任务键JSON
	ConfigJson              string      `json:"configJson"              orm:"config_json"                description:"可公开配置JSON"`                                  // 可公开配置JSON
	PrivateConfigJson       string      `json:"privateConfigJson"       orm:"private_config_json"        description:"私有配置JSON"`                                   // 私有配置JSON
	TryOnTaskNo             string      `json:"tryOnTaskNo"             orm:"try_on_task_no"             description:"关联试衣任务编号"`                                   // 关联试衣任务编号
	FinishedAt              *gtime.Time `json:"finishedAt"              orm:"finished_at"                description:"完成时间"`                                       // 完成时间
	CreatedAt               *gtime.Time `json:"createdAt"               orm:"created_at"                 description:"创建时间"`                                       // 创建时间
	UpdatedAt               *gtime.Time `json:"updatedAt"               orm:"updated_at"                 description:"更新时间"`                                       // 更新时间
	DeletedAt               *gtime.Time `json:"deletedAt"               orm:"deleted_at"                 description:"删除时间"`                                       // 删除时间
}
