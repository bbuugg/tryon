package entity

import "github.com/gogf/gf/v2/os/gtime"

type AiWorkflowRunTask struct {
	Id                      uint64      `json:"id" orm:"id"`
	RunId                   uint64      `json:"runId" orm:"run_id"`
	WorkflowId              uint64      `json:"workflowId" orm:"workflow_id"`
	TaskKey                 string      `json:"taskKey" orm:"task_key"`
	TaskName                string      `json:"taskName" orm:"task_name"`
	Binding                 string      `json:"binding" orm:"binding"`
	TaskType                string      `json:"taskType" orm:"task_type"`
	Status                  string      `json:"status" orm:"status"`
	SortOrder               int         `json:"sortOrder" orm:"sort_order"`
	PredecessorTaskKeysJson string      `json:"predecessorTaskKeysJson" orm:"predecessor_task_keys_json"`
	SuccessorTaskKeysJson   string      `json:"successorTaskKeysJson" orm:"successor_task_keys_json"`
	ConfigJson              string      `json:"configJson" orm:"config_json"`
	PrivateConfigJson       string      `json:"privateConfigJson" orm:"private_config_json"`
	TryOnTaskNo             string      `json:"tryOnTaskNo" orm:"try_on_task_no"`
	FinishedAt              *gtime.Time `json:"finishedAt" orm:"finished_at"`
	CreatedAt               *gtime.Time `json:"createdAt" orm:"created_at"`
	UpdatedAt               *gtime.Time `json:"updatedAt" orm:"updated_at"`
	DeletedAt               *gtime.Time `json:"deletedAt" orm:"deleted_at"`
}