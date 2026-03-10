package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type AiWorkflowRunDao struct {
	table    string
	group    string
	columns  AiWorkflowRunColumns
	handlers []gdb.ModelHandler
}

type AiWorkflowRunColumns struct {
	Id                   string
	RunNo                string
	WorkflowId           string
	WorkflowNo           string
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
	FinishedAt           string
	CreatedAt            string
	UpdatedAt            string
	DeletedAt            string
}

var aiWorkflowRunColumns = AiWorkflowRunColumns{
	Id:                   "id",
	RunNo:                "run_no",
	WorkflowId:           "workflow_id",
	WorkflowNo:           "workflow_no",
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
	FinishedAt:           "finished_at",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
	DeletedAt:            "deleted_at",
}

func NewAiWorkflowRunDao(handlers ...gdb.ModelHandler) *AiWorkflowRunDao {
	return &AiWorkflowRunDao{group: "default", table: "ai_workflow_run", columns: aiWorkflowRunColumns, handlers: handlers}
}

func (dao *AiWorkflowRunDao) DB() gdb.DB { return g.DB(dao.group) }

func (dao *AiWorkflowRunDao) Table() string { return dao.table }

func (dao *AiWorkflowRunDao) Columns() AiWorkflowRunColumns { return dao.columns }

func (dao *AiWorkflowRunDao) Group() string { return dao.group }

func (dao *AiWorkflowRunDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *AiWorkflowRunDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}