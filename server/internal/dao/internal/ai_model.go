// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AiModelDao is the data access object for the table ai_model.
type AiModelDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AiModelColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AiModelColumns defines and stores column names for the table ai_model.
type AiModelColumns struct {
	Id          string // 主键ID
	ProviderId  string // 服务商ID
	ModelKey    string // 模型标识，如 v3
	ModelName   string // 模型名称
	Description string // 模型描述
	Capability  string // 能力类型，如 image-edit/image-generate
	Status      string // 状态：0禁用/1启用
	IsDefault   string // 是否默认模型：0否/1是
	Sort        string // 排序值，越小越靠前
	ConfigJson  string // 扩展配置JSON
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	DeletedAt   string // 删除时间
}

// aiModelColumns holds the columns for the table ai_model.
var aiModelColumns = AiModelColumns{
	Id:          "id",
	ProviderId:  "provider_id",
	ModelKey:    "model_key",
	ModelName:   "model_name",
	Description: "description",
	Capability:  "capability",
	Status:      "status",
	IsDefault:   "is_default",
	Sort:        "sort",
	ConfigJson:  "config_json",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewAiModelDao creates and returns a new DAO object for table data access.
func NewAiModelDao(handlers ...gdb.ModelHandler) *AiModelDao {
	return &AiModelDao{
		group:    "default",
		table:    "ai_model",
		columns:  aiModelColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AiModelDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AiModelDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AiModelDao) Columns() AiModelColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AiModelDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AiModelDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AiModelDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
