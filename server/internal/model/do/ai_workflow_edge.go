package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type AiWorkflowEdge struct {
	g.Meta        `orm:"table:ai_workflow_edge, do:true"`
	Id            any
	WorkflowId    any
	EdgeKey       any
	SourceTaskKey any
	TargetTaskKey any
	SortOrder     any
	CreatedAt     *gtime.Time
	UpdatedAt     *gtime.Time
	DeletedAt     *gtime.Time
}