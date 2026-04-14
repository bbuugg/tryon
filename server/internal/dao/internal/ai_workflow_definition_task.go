// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AiWorkflowDefinitionTaskDao is the data access object for the table ai_workflow_definition_task.
type AiWorkflowDefinitionTaskDao struct {
	table    string                          // table is the underlying table name of the DAO.
	group    string                          // group is the database configuration group name of the current DAO.
	columns  AiWorkflowDefinitionTaskColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler              // handlers for customized model modification.
}

// AiWorkflowDefinitionTaskColumns defines and stores column names for the table ai_workflow_definition_task.
type AiWorkflowDefinitionTaskColumns struct {
	Id                string // 主键ID
	WorkflowId        string // 工作流ID
	TaskKey           string // 任务键，对应节点ID
	TaskName          string // 任务名称
	Binding           string // 任务绑定标识
	TaskType          string // 任务类型
	SortOrder         string // 排序值
	ConfigJson        string // 可公开配置JSON
	PrivateConfigJson string // 私有配置JSON
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
	DeletedAt         string // 删除时间
}

// aiWorkflowDefinitionTaskColumns holds the columns for the table ai_workflow_definition_task.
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

// NewAiWorkflowDefinitionTaskDao creates and returns a new DAO object for table data access.
func NewAiWorkflowDefinitionTaskDao(handlers ...gdb.ModelHandler) *AiWorkflowDefinitionTaskDao {
	return &AiWorkflowDefinitionTaskDao{
		group:    "default",
		table:    "ai_workflow_definition_task",
		columns:  aiWorkflowDefinitionTaskColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AiWorkflowDefinitionTaskDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AiWorkflowDefinitionTaskDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AiWorkflowDefinitionTaskDao) Columns() AiWorkflowDefinitionTaskColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AiWorkflowDefinitionTaskDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AiWorkflowDefinitionTaskDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AiWorkflowDefinitionTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
