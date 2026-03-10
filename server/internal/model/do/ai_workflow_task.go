package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflowTask is the golang structure of table ai_workflow_task for DAO operations like Where/Data.
type AiWorkflowTask struct {
	g.Meta               `orm:"table:ai_workflow_task, do:true"`
	Id                   any
	TaskNo               any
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
	CreatedAt            *gtime.Time
	UpdatedAt            *gtime.Time
	DeletedAt            *gtime.Time
}