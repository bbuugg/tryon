// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AiWorkflowEdgeDao is the data access object for the table ai_workflow_edge.
type AiWorkflowEdgeDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  AiWorkflowEdgeColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// AiWorkflowEdgeColumns defines and stores column names for the table ai_workflow_edge.
type AiWorkflowEdgeColumns struct {
	Id            string // 主键ID
	WorkflowId    string // 工作流ID
	EdgeKey       string // 边标识
	SourceTaskKey string // 前置任务键
	TargetTaskKey string // 后置任务键
	SortOrder     string // 排序值
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	DeletedAt     string // 删除时间
}

// aiWorkflowEdgeColumns holds the columns for the table ai_workflow_edge.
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

// NewAiWorkflowEdgeDao creates and returns a new DAO object for table data access.
func NewAiWorkflowEdgeDao(handlers ...gdb.ModelHandler) *AiWorkflowEdgeDao {
	return &AiWorkflowEdgeDao{
		group:    "default",
		table:    "ai_workflow_edge",
		columns:  aiWorkflowEdgeColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AiWorkflowEdgeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AiWorkflowEdgeDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AiWorkflowEdgeDao) Columns() AiWorkflowEdgeColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AiWorkflowEdgeDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AiWorkflowEdgeDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *AiWorkflowEdgeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
