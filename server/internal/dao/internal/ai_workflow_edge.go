package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type AiWorkflowEdgeDao struct {
	table    string
	group    string
	columns  AiWorkflowEdgeColumns
	handlers []gdb.ModelHandler
}

type AiWorkflowEdgeColumns struct {
	Id            string
	WorkflowId    string
	EdgeKey       string
	SourceTaskKey string
	TargetTaskKey string
	SortOrder     string
	CreatedAt     string
	UpdatedAt     string
	DeletedAt     string
}

var aiWorkflowEdgeColumns = AiWorkflowEdgeColumns{
	Id:            "id",
	WorkflowId:    "workflow_id",
	EdgeKey:       "edge_key",
	SourceTaskKey: "source_task_key",
	TargetTaskKey: "target_task_key",
	SortOrder:     "sort_order",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	DeletedAt:     "deleted_at",
}

func NewAiWorkflowEdgeDao(handlers ...gdb.ModelHandler) *AiWorkflowEdgeDao {
	return &AiWorkflowEdgeDao{group: "default", table: "ai_workflow_edge", columns: aiWorkflowEdgeColumns, handlers: handlers}
}

func (dao *AiWorkflowEdgeDao) DB() gdb.DB { return g.DB(dao.group) }

func (dao *AiWorkflowEdgeDao) Table() string { return dao.table }

func (dao *AiWorkflowEdgeDao) Columns() AiWorkflowEdgeColumns { return dao.columns }

func (dao *AiWorkflowEdgeDao) Group() string { return dao.group }

func (dao *AiWorkflowEdgeDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *AiWorkflowEdgeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}