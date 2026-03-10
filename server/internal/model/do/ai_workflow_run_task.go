package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type AiWorkflowRunTask struct {
	g.Meta                  `orm:"table:ai_workflow_run_task, do:true"`
	Id                      any
	RunId                   any
	WorkflowId              any
	TaskKey                 any
	TaskName                any
	Binding                 any
	TaskType                any
	Status                  any
	SortOrder               any
	PredecessorTaskKeysJson any
	SuccessorTaskKeysJson   any
	ConfigJson              any
	PrivateConfigJson       any
	TryOnTaskNo             any
	FinishedAt              *gtime.Time
	CreatedAt               *gtime.Time
	UpdatedAt               *gtime.Time
	DeletedAt               *gtime.Time
}