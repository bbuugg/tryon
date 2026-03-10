package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AiWorkflowTaskDao is the data access object for the table ai_workflow_task.
type AiWorkflowTaskDao struct {
	table    string
	group    string
	columns  AiWorkflowTaskColumns
	handlers []gdb.ModelHandler
}

type AiWorkflowTaskColumns struct {
	Id                   string
	TaskNo               string
	UserId               string
	Status               string
	TryOnTaskNo          string
	Prompt               string
	ProviderKey          string
	ModelKey             string
	GarmentType          string
	FitPriority          string
	Strength             string
	ModelImageName       string
	ModelImageUrl        string
	GarmentImageName     string
	GarmentImageUrl      string
	WorkflowSnapshotJson string
	CompiledPlanJson     string
	IsPublic             string
	CreatedAt            string
	UpdatedAt            string
	DeletedAt            string
}

var aiWorkflowTaskColumns = AiWorkflowTaskColumns{
	Id:                   "id",
	TaskNo:               "task_no",
	UserId:               "user_id",
	Status:               "status",
	TryOnTaskNo:          "try_on_task_no",
	Prompt:               "prompt",
	ProviderKey:          "provider_key",
	ModelKey:             "model_key",
	GarmentType:          "garment_type",
	FitPriority:          "fit_priority",
	Strength:             "strength",
	ModelImageName:       "model_image_name",
	ModelImageUrl:        "model_image_url",
	GarmentImageName:     "garment_image_name",
	GarmentImageUrl:      "garment_image_url",
	WorkflowSnapshotJson: "workflow_snapshot_json",
	CompiledPlanJson:     "compiled_plan_json",
	IsPublic:             "is_public",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
	DeletedAt:            "deleted_at",
}

func NewAiWorkflowTaskDao(handlers ...gdb.ModelHandler) *AiWorkflowTaskDao {
	return &AiWorkflowTaskDao{group: "default", table: "ai_workflow_task", columns: aiWorkflowTaskColumns, handlers: handlers}
}

func (dao *AiWorkflowTaskDao) DB() gdb.DB { return g.DB(dao.group) }

func (dao *AiWorkflowTaskDao) Table() string { return dao.table }

func (dao *AiWorkflowTaskDao) Columns() AiWorkflowTaskColumns { return dao.columns }

func (dao *AiWorkflowTaskDao) Group() string { return dao.group }

func (dao *AiWorkflowTaskDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *AiWorkflowTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}