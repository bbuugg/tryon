// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AiWorkflowRun is the golang structure for table ai_workflow_run.
type AiWorkflowRun struct {
	Id                   uint64      `json:"id"                   orm:"id"                     description:"主键ID"`                                     // 主键ID
	RunNo                string      `json:"runNo"                orm:"run_no"                 description:"运行编号"`                                     // 运行编号
	WorkflowId           uint64      `json:"workflowId"           orm:"workflow_id"            description:"工作流ID"`                                    // 工作流ID
	WorkflowNo           string      `json:"workflowNo"           orm:"workflow_no"            description:"工作流编号"`                                    // 工作流编号
	UserId               string      `json:"userId"               orm:"user_id"                description:"用户 UUID"`                                  // 用户 UUID
	Status               string      `json:"status"               orm:"status"                 description:"运行状态：pending/processing/succeeded/failed"` // 运行状态：pending/processing/succeeded/failed
	TryOnTaskNo          string      `json:"tryOnTaskNo"          orm:"try_on_task_no"         description:"关联试衣任务编号"`                                 // 关联试衣任务编号
	Prompt               string      `json:"prompt"               orm:"prompt"                 description:"运行提示词"`                                    // 运行提示词
	ProviderKey          string      `json:"providerKey"          orm:"provider_key"           description:"服务商标识"`                                    // 服务商标识
	ModelKey             string      `json:"modelKey"             orm:"model_key"              description:"模型标识"`                                     // 模型标识
	GarmentType          string      `json:"garmentType"          orm:"garment_type"           description:"服装类型"`                                     // 服装类型
	FitPriority          string      `json:"fitPriority"          orm:"fit_priority"           description:"试衣优先策略"`                                   // 试衣优先策略
	Strength             uint        `json:"strength"             orm:"strength"               description:"服装保留强度，范围0-100"`                           // 服装保留强度，范围0-100
	ModelImageName       string      `json:"modelImageName"       orm:"model_image_name"       description:"模特图文件名"`                                   // 模特图文件名
	ModelImageUrl        string      `json:"modelImageUrl"        orm:"model_image_url"        description:"模特图地址"`                                    // 模特图地址
	GarmentImageName     string      `json:"garmentImageName"     orm:"garment_image_name"     description:"服饰图文件名"`                                   // 服饰图文件名
	GarmentImageUrl      string      `json:"garmentImageUrl"      orm:"garment_image_url"      description:"服饰图地址"`                                    // 服饰图地址
	WorkflowSnapshotJson string      `json:"workflowSnapshotJson" orm:"workflow_snapshot_json" description:"运行快照JSON"`                                 // 运行快照JSON
	CompiledPlanJson     string      `json:"compiledPlanJson"     orm:"compiled_plan_json"     description:"执行计划JSON"`                                 // 执行计划JSON
	IsPublic             uint        `json:"isPublic"             orm:"is_public"              description:"是否公开分享：0否/1是"`                             // 是否公开分享：0否/1是
	FinishedAt           *gtime.Time `json:"finishedAt"           orm:"finished_at"            description:"完成时间"`                                     // 完成时间
	CreatedAt            *gtime.Time `json:"createdAt"            orm:"created_at"             description:"创建时间"`                                     // 创建时间
	UpdatedAt            *gtime.Time `json:"updatedAt"            orm:"updated_at"             description:"更新时间"`                                     // 更新时间
	DeletedAt            *gtime.Time `json:"deletedAt"            orm:"deleted_at"             description:"删除时间"`                                     // 删除时间
}
