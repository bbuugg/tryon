// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AiWorkflowRunTaskDao is the data access object for the table ai_workflow_run_task.
type AiWorkflowRunTaskDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  AiWorkflowRunTaskColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// AiWorkflowRunTaskColumns defines and stores column names for the table ai_workflow_run_task.
type AiWorkflowRunTaskColumns struct {
	Id                      string // 主键ID
	RunId                   string // 运行ID
	WorkflowId              string // 工作流ID
	TaskKey                 string // 任务键
	TaskName                string // 任务名称
	Binding                 string // 任务绑定标识
	TaskType                string // 任务类型
	Status                  string // 运行任务状态：pending/processing/succeeded/failed
	SortOrder               string // 排序值
	PredecessorTaskKeysJson string // 前置任务键JSON
	SuccessorTaskKeysJson   string // 后置任务键JSON
	ConfigJson              string // 可公开配置JSON
	PrivateConfigJson       string // 私有配置JSON
	TryOnTaskNo             string // 关联试衣任务编号
	FinishedAt              string // 完成时间
	CreatedAt               string // 创建时间
	UpdatedAt               string // 更新时间
	DeletedAt               string // 删除时间
}

// aiWorkflowRunTaskColumns holds the columns for the table ai_workflow_run_task.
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

// NewAiWorkflowRunTaskDao creates and returns a new DAO object for table data access.
func NewAiWorkflowRunTaskDao(handlers ...gdb.ModelHandler) *AiWorkflowRunTaskDao {
	return &AiWorkflowRunTaskDao{
		group:    "default",
		table:    "ai_workflow_run_task",
		columns:  aiWorkflowRunTaskColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AiWorkflowRunTaskDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AiWorkflowRunTaskDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AiWorkflowRunTaskDao) Columns() AiWorkflowRunTaskColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AiWorkflowRunTaskDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AiWorkflowRunTaskDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AiWorkflowRunTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
