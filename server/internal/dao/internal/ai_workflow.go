// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AiWorkflowDao is the data access object for the table ai_workflow.
type AiWorkflowDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AiWorkflowColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AiWorkflowColumns defines and stores column names for the table ai_workflow.
type AiWorkflowColumns struct {
	Id          string // 主键ID
	WorkflowNo  string // 工作流编号
	UserId      string // 用户 UUID
	Name        string // 工作流名称
	Description string // 工作流描述
	Category    string // 工作流分类
	Status      string // 工作流状态：draft/enabled/disabled
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	DeletedAt   string // 删除时间
}

// aiWorkflowColumns holds the columns for the table ai_workflow.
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

// NewAiWorkflowDao creates and returns a new DAO object for table data access.
func NewAiWorkflowDao(handlers ...gdb.ModelHandler) *AiWorkflowDao {
	return &AiWorkflowDao{
		group:    "default",
		table:    "ai_workflow",
		columns:  aiWorkflowColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AiWorkflowDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AiWorkflowDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AiWorkflowDao) Columns() AiWorkflowColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AiWorkflowDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AiWorkflowDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AiWorkflowDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
