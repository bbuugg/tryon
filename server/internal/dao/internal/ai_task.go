// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AiTaskDao is the data access object for the table ai_task.
type AiTaskDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AiTaskColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AiTaskColumns defines and stores column names for the table ai_task.
type AiTaskColumns struct {
	Id          string // 主键ID
	TaskNo      string // 任务编号
	UserId      string // 用户 UUID
	TaskType    string // 任务类型: image_tryon, video_snapshot, etc.
	Status      string // 任务状态：pending/processing/succeeded/failed
	ProviderKey string // 服务商标识
	ModelKey    string // 模型标识
	ParamsJson  string // 输入参数JSON
	ResultJson  string // 输出结果JSON
	FailReason  string // 失败原因
	FinishedAt  string // 完成时间
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	DeletedAt   string // 删除时间
}

// aiTaskColumns holds the columns for the table ai_task.
var aiTaskColumns = AiTaskColumns{
	Id:          "id",
	TaskNo:      "task_no",
	UserId:      "user_id",
	TaskType:    "task_type",
	Status:      "status",
	ProviderKey: "provider_key",
	ModelKey:    "model_key",
	ParamsJson:  "params_json",
	ResultJson:  "result_json",
	FailReason:  "fail_reason",
	FinishedAt:  "finished_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewAiTaskDao creates and returns a new DAO object for table data access.
func NewAiTaskDao(handlers ...gdb.ModelHandler) *AiTaskDao {
	return &AiTaskDao{
		group:    "default",
		table:    "ai_task",
		columns:  aiTaskColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AiTaskDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AiTaskDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AiTaskDao) Columns() AiTaskColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AiTaskDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AiTaskDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AiTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
