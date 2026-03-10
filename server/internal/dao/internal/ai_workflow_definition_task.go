package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type AiWorkflowDefinitionTaskDao struct {
	table    string
	group    string
	columns  AiWorkflowDefinitionTaskColumns
	handlers []gdb.ModelHandler
}

type AiWorkflowDefinitionTaskColumns struct {
	Id                string
	WorkflowId        string
	TaskKey           string
	TaskName          string
	Binding           string
	TaskType          string
	SortOrder         string
	ConfigJson        string
	PrivateConfigJson string
	CreatedAt         string
	UpdatedAt         string
	DeletedAt         string
}

var aiWorkflowDefinitionTaskColumns = AiWorkflowDefinitionTaskColumns{
	Id:                "id",
	WorkflowId:        "workflow_id",
	TaskKey:           "task_key",
	TaskName:          "task_name",
	Binding:           "binding",
	TaskType:          "task_type",
	SortOrder:         "sort_order",
	ConfigJson:        "config_json",
	PrivateConfigJson: "private_config_json",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
	DeletedAt:         "deleted_at",
}

func NewAiWorkflowDefinitionTaskDao(handlers ...gdb.ModelHandler) *AiWorkflowDefinitionTaskDao {
	return &AiWorkflowDefinitionTaskDao{group: "default", table: "ai_workflow_definition_task", columns: aiWorkflowDefinitionTaskColumns, handlers: handlers}
}

func (dao *AiWorkflowDefinitionTaskDao) DB() gdb.DB { return g.DB(dao.group) }

func (dao *AiWorkflowDefinitionTaskDao) Table() string { return dao.table }

func (dao *AiWorkflowDefinitionTaskDao) Columns() AiWorkflowDefinitionTaskColumns { return dao.columns }

func (dao *AiWorkflowDefinitionTaskDao) Group() string { return dao.group }

func (dao *AiWorkflowDefinitionTaskDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *AiWorkflowDefinitionTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}