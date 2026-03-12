// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AiProviderDao is the data access object for the table ai_provider.
type AiProviderDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AiProviderColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AiProviderColumns defines and stores column names for the table ai_provider.
type AiProviderColumns struct {
	Id           string // 主键ID
	ProviderKey  string // 服务商标识，如 openai
	AdapterKey   string // 适配器标识，如 openai
	ProviderName string // 服务商名称
	Description  string // 服务商描述
	Status       string // 状态：0禁用/1启用
	Sort         string // 排序值，越小越靠前
	ConfigJson   string // 扩展配置JSON
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
	DeletedAt    string // 删除时间
}

// aiProviderColumns holds the columns for the table ai_provider.
var aiProviderColumns = AiProviderColumns{
	Id:           "id",
	ProviderKey:  "provider_key",
	AdapterKey:   "adapter_key",
	ProviderName: "provider_name",
	Description:  "description",
	Status:       "status",
	Sort:         "sort",
	ConfigJson:   "config_json",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	DeletedAt:    "deleted_at",
}

// NewAiProviderDao creates and returns a new DAO object for table data access.
func NewAiProviderDao(handlers ...gdb.ModelHandler) *AiProviderDao {
	return &AiProviderDao{
		group:    "default",
		table:    "ai_provider",
		columns:  aiProviderColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AiProviderDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AiProviderDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AiProviderDao) Columns() AiProviderColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AiProviderDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AiProviderDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AiProviderDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
