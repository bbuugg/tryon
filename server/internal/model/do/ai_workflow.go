package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type AiWorkflow struct {
	g.Meta      `orm:"table:ai_workflow, do:true"`
	Id          any
	WorkflowNo  any
	UserId      any
	Name        any
	Description any
	Category    any
	Status      any
	CreatedAt   *gtime.Time
	UpdatedAt   *gtime.Time
	DeletedAt   *gtime.Time
}