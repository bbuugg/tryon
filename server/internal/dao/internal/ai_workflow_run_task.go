package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type AiWorkflowRunTaskDao struct {
	table    string
	group    string
	columns  AiWorkflowRunTaskColumns
	handlers []gdb.ModelHandler
}

type AiWorkflowRunTaskColumns struct {
	Id                      string
	RunId                   string
	WorkflowId              string
	TaskKey                 string
	TaskName                string
	Binding                 string
	TaskType                string
	Status                  string
	SortOrder               string
	PredecessorTaskKeysJson string
	SuccessorTaskKeysJson   string
	ConfigJson              string
	PrivateConfigJson       string
	TryOnTaskNo             string
	FinishedAt              string
	CreatedAt               string
	UpdatedAt               string
	DeletedAt               string
}

var aiWorkflowRunTaskColumns = AiWorkflowRunTaskColumns{
	Id:                      "id",
	RunId:                   "run_id",
	WorkflowId:              "workflow_id",
	TaskKey:                 "task_key",
	TaskName:                "task_name",
	Binding:                 "binding",
	TaskType:                "task_type",
	Status:                  "status",
	SortOrder:               "sort_order",
	PredecessorTaskKeysJson: "predecessor_task_keys_json",
	SuccessorTaskKeysJson:   "successor_task_keys_json",
	ConfigJson:              "config_json",
	PrivateConfigJson:       "private_config_json",
	TryOnTaskNo:             "try_on_task_no",
	FinishedAt:              "finished_at",
	CreatedAt:               "created_at",
	UpdatedAt:               "updated_at",
	DeletedAt:               "deleted_at",
}

func NewAiWorkflowRunTaskDao(handlers ...gdb.ModelHandler) *AiWorkflowRunTaskDao {
	return &AiWorkflowRunTaskDao{group: "default", table: "ai_workflow_run_task", columns: aiWorkflowRunTaskColumns, handlers: handlers}
}

func (dao *AiWorkflowRunTaskDao) DB() gdb.DB { return g.DB(dao.group) }

func (dao *AiWorkflowRunTaskDao) Table() string { return dao.table }

func (dao *AiWorkflowRunTaskDao) Columns() AiWorkflowRunTaskColumns { return dao.columns }

func (dao *AiWorkflowRunTaskDao) Group() string { return dao.group }

func (dao *AiWorkflowRunTaskDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *AiWorkflowRunTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}