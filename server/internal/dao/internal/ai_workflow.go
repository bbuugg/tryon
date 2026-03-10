package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type AiWorkflowDao struct {
	table    string
	group    string
	columns  AiWorkflowColumns
	handlers []gdb.ModelHandler
}

type AiWorkflowColumns struct {
	Id          string
	WorkflowNo  string
	UserId      string
	Name        string
	Description string
	Category    string
	Status      string
	CreatedAt   string
	UpdatedAt   string
	DeletedAt   string
}

var aiWorkflowColumns = AiWorkflowColumns{
	Id:          "id",
	WorkflowNo:  "workflow_no",
	UserId:      "user_id",
	Name:        "name",
	Description: "description",
	Category:    "category",
	Status:      "status",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

func NewAiWorkflowDao(handlers ...gdb.ModelHandler) *AiWorkflowDao {
	return &AiWorkflowDao{group: "default", table: "ai_workflow", columns: aiWorkflowColumns, handlers: handlers}
}

func (dao *AiWorkflowDao) DB() gdb.DB { return g.DB(dao.group) }

func (dao *AiWorkflowDao) Table() string { return dao.table }

func (dao *AiWorkflowDao) Columns() AiWorkflowColumns { return dao.columns }

func (dao *AiWorkflowDao) Group() string { return dao.group }

func (dao *AiWorkflowDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *AiWorkflowDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}