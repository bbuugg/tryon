package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type AiWorkflowDefinitionTask struct {
	g.Meta            `orm:"table:ai_workflow_definition_task, do:true"`
	Id                any
	WorkflowId        any
	TaskKey           any
	TaskName          any
	Binding           any
	TaskType          any
	SortOrder         any
	ConfigJson        any
	PrivateConfigJson any
	CreatedAt         *gtime.Time
	UpdatedAt         *gtime.Time
	DeletedAt         *gtime.Time
}