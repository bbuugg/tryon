package entity

import "github.com/gogf/gf/v2/os/gtime"

type AiWorkflowDefinitionTask struct {
	Id                uint64      `json:"id" orm:"id"`
	WorkflowId        uint64      `json:"workflowId" orm:"workflow_id"`
	TaskKey           string      `json:"taskKey" orm:"task_key"`
	TaskName          string      `json:"taskName" orm:"task_name"`
	Binding           string      `json:"binding" orm:"binding"`
	TaskType          string      `json:"taskType" orm:"task_type"`
	SortOrder         int         `json:"sortOrder" orm:"sort_order"`
	ConfigJson        string      `json:"configJson" orm:"config_json"`
	PrivateConfigJson string      `json:"privateConfigJson" orm:"private_config_json"`
	CreatedAt         *gtime.Time `json:"createdAt" orm:"created_at"`
	UpdatedAt         *gtime.Time `json:"updatedAt" orm:"updated_at"`
	DeletedAt         *gtime.Time `json:"deletedAt" orm:"deleted_at"`
}