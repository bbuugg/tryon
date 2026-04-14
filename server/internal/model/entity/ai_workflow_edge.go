// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflowEdge is the golang structure for table ai_workflow_edge.
type AiWorkflowEdge struct {
	Id            uint64      `json:"id"            orm:"id"              description:"主键ID"`  // 主键ID
	WorkflowId    uint64      `json:"workflowId"    orm:"workflow_id"     description:"工作流ID"` // 工作流ID
	EdgeKey       string      `json:"edgeKey"       orm:"edge_key"        description:"边标识"`   // 边标识
	SourceTaskKey string      `json:"sourceTaskKey" orm:"source_task_key" description:"前置任务键"` // 前置任务键
	TargetTaskKey string      `json:"targetTaskKey" orm:"target_task_key" description:"后置任务键"` // 后置任务键
	SortOrder     int         `json:"sortOrder"     orm:"sort_order"      description:"排序值"`   // 排序值
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"      description:"创建时间"`  // 创建时间
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"      description:"更新时间"`  // 更新时间
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"      description:"删除时间"`  // 删除时间
}
