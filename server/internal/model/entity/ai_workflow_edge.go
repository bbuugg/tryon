package entity

import "github.com/gogf/gf/v2/os/gtime"

type AiWorkflowEdge struct {
	Id            uint64      `json:"id" orm:"id"`
	WorkflowId    uint64      `json:"workflowId" orm:"workflow_id"`
	EdgeKey       string      `json:"edgeKey" orm:"edge_key"`
	SourceTaskKey string      `json:"sourceTaskKey" orm:"source_task_key"`
	TargetTaskKey string      `json:"targetTaskKey" orm:"target_task_key"`
	SortOrder     int         `json:"sortOrder" orm:"sort_order"`
	CreatedAt     *gtime.Time `json:"createdAt" orm:"created_at"`
	UpdatedAt     *gtime.Time `json:"updatedAt" orm:"updated_at"`
	DeletedAt     *gtime.Time `json:"deletedAt" orm:"deleted_at"`
}