package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type AiWorkflowRun struct {
	g.Meta               `orm:"table:ai_workflow_run, do:true"`
	Id                   any
	RunNo                any
	WorkflowId           any
	WorkflowNo           any
	UserId               any
	Status               any
	TryOnTaskNo          any
	Prompt               any
	ProviderKey          any
	ModelKey             any
	GarmentType          any
	FitPriority          any
	Strength             any
	ModelImageName       any
	ModelImageUrl        any
	GarmentImageName     any
	GarmentImageUrl      any
	WorkflowSnapshotJson any
	CompiledPlanJson     any
	IsPublic             any
	FinishedAt           *gtime.Time
	CreatedAt            *gtime.Time
	UpdatedAt            *gtime.Time
	DeletedAt            *gtime.Time
}