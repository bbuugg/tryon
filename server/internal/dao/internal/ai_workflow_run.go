// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AiWorkflowRunDao is the data access object for the table ai_workflow_run.
type AiWorkflowRunDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  AiWorkflowRunColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// AiWorkflowRunColumns defines and stores column names for the table ai_workflow_run.
type AiWorkflowRunColumns struct {
	Id                   string // 主键ID
	RunNo                string // 运行编号
	WorkflowId           string // 工作流ID
	WorkflowNo           string // 工作流编号
	UserId               string // 用户 UUID
	Status               string // 运行状态：pending/processing/succeeded/failed
	TryOnTaskNo          string // 关联试衣任务编号
	Prompt               string // 运行提示词
	ProviderKey          string // 服务商标识
	ModelKey             string // 模型标识
	GarmentType          string // 服装类型
	FitPriority          string // 试衣优先策略
	Strength             string // 服装保留强度，范围0-100
	ModelImageName       string // 模特图文件名
	ModelImageUrl        string // 模特图地址
	GarmentImageName     string // 服饰图文件名
	GarmentImageUrl      string // 服饰图地址
	WorkflowSnapshotJson string // 运行快照JSON
	CompiledPlanJson     string // 执行计划JSON
	IsPublic             string // 是否公开分享：0否/1是
	FinishedAt           string // 完成时间
	CreatedAt            string // 创建时间
	UpdatedAt            string // 更新时间
	DeletedAt            string // 删除时间
}

// aiWorkflowRunColumns holds the columns for the table ai_workflow_run.
var aiWorkflowRunColumns = AiWorkflowRunColumns{
	Id:                   "id",
	RunNo:                "run_no",
	WorkflowId:           "workflow_id",
	WorkflowNo:           "workflow_no",
	UserId:               "user_id",
	Status:               "status",
	TryOnTaskNo:          "try_on_task_no",
	Prompt:               "prompt",
	ProviderKey:          "provider_key",
	ModelKey:             "model_key",
	GarmentType:          "garment_type",
	FitPriority:          "fit_priority",
	Strength:             "strength",
	ModelImageName:       "model_image_name",
	ModelImageUrl:        "model_image_url",
	GarmentImageName:     "garment_image_name",
	GarmentImageUrl:      "garment_image_url",
	WorkflowSnapshotJson: "workflow_snapshot_json",
	CompiledPlanJson:     "compiled_plan_json",
	IsPublic:             "is_public",
	FinishedAt:           "finished_at",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
	DeletedAt:            "deleted_at",
}

// NewAiWorkflowRunDao creates and returns a new DAO object for table data access.
func NewAiWorkflowRunDao(handlers ...gdb.ModelHandler) *AiWorkflowRunDao {
	return &AiWorkflowRunDao{
		group:    "default",
		table:    "ai_workflow_run",
		columns:  aiWorkflowRunColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AiWorkflowRunDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AiWorkflowRunDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AiWorkflowRunDao) Columns() AiWorkflowRunColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AiWorkflowRunDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AiWorkflowRunDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AiWorkflowRunDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
