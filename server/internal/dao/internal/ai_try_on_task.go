// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AiTryOnTaskDao is the data access object for the table ai_try_on_task.
type AiTryOnTaskDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AiTryOnTaskColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AiTryOnTaskColumns defines and stores column names for the table ai_try_on_task.
type AiTryOnTaskColumns struct {
	Id               string // 主键ID
	TaskNo           string // 任务编号
	UserId           string // 用户 UUID
	Status           string // 任务状态：pending/processing/succeeded/failed
	Prompt           string // 试衣提示词
	ProviderKey      string // 服务商标识
	ModelKey         string // 模型标识
	GarmentType      string // 服装类型
	FitPriority      string // 试衣优先策略
	Strength         string // 服装保留强度，范围0-100
	ModelImageName   string // 模特图文件名
	ModelImageUrl    string // 模特图地址
	ModelImageNo     string // 使用的他人模特图编号，空=自己上传
	GarmentImageName string // 服饰图文件名
	GarmentImageUrl  string // 服饰图地址
	ResultImageName  string // 结果图文件名
	ResultImageUrl   string // 结果图地址
	ResultSummary    string // 结果摘要
	FailReason       string // 失败原因
	IsPublic         string // 是否公开分享：0否/1是
	FinishedAt       string // 完成时间
	CreatedAt        string // 创建时间
	UpdatedAt        string // 更新时间
	DeletedAt        string // 删除时间
}

// aiTryOnTaskColumns holds the columns for the table ai_try_on_task.
var aiTryOnTaskColumns = AiTryOnTaskColumns{
	Id:               "id",
	TaskNo:           "task_no",
	UserId:           "user_id",
	Status:           "status",
	Prompt:           "prompt",
	ProviderKey:      "provider_key",
	ModelKey:         "model_key",
	GarmentType:      "garment_type",
	FitPriority:      "fit_priority",
	Strength:         "strength",
	ModelImageName:   "model_image_name",
	ModelImageUrl:    "model_image_url",
	ModelImageNo:     "model_image_no",
	GarmentImageName: "garment_image_name",
	GarmentImageUrl:  "garment_image_url",
	ResultImageName:  "result_image_name",
	ResultImageUrl:   "result_image_url",
	ResultSummary:    "result_summary",
	FailReason:       "fail_reason",
	IsPublic:         "is_public",
	FinishedAt:       "finished_at",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
	DeletedAt:        "deleted_at",
}

// NewAiTryOnTaskDao creates and returns a new DAO object for table data access.
func NewAiTryOnTaskDao(handlers ...gdb.ModelHandler) *AiTryOnTaskDao {
	return &AiTryOnTaskDao{
		group:    "default",
		table:    "ai_try_on_task",
		columns:  aiTryOnTaskColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AiTryOnTaskDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AiTryOnTaskDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AiTryOnTaskDao) Columns() AiTryOnTaskColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AiTryOnTaskDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AiTryOnTaskDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AiTryOnTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
