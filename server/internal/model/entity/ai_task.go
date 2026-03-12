// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AiTask is the golang structure for table ai_task.
type AiTask struct {
	Id          uint64      `json:"id"          orm:"id"           description:"主键ID"`                                     // 主键ID
	TaskNo      string      `json:"taskNo"      orm:"task_no"      description:"任务编号"`                                     // 任务编号
	UserId      string      `json:"userId"      orm:"user_id"      description:"用户 UUID"`                                  // 用户 UUID
	TaskType    string      `json:"taskType"    orm:"task_type"    description:"任务类型: image_tryon, video_snapshot, etc."`  // 任务类型: image_tryon, video_snapshot, etc.
	Status      string      `json:"status"      orm:"status"       description:"任务状态：pending/processing/succeeded/failed"` // 任务状态：pending/processing/succeeded/failed
	ProviderKey string      `json:"providerKey" orm:"provider_key" description:"服务商标识"`                                    // 服务商标识
	ModelKey    string      `json:"modelKey"    orm:"model_key"    description:"模型标识"`                                     // 模型标识
	ParamsJson  string      `json:"paramsJson"  orm:"params_json"  description:"输入参数JSON"`                                 // 输入参数JSON
	ResultJson  string      `json:"resultJson"  orm:"result_json"  description:"输出结果JSON"`                                 // 输出结果JSON
	FailReason  string      `json:"failReason"  orm:"fail_reason"  description:"失败原因"`                                     // 失败原因
	FinishedAt  *gtime.Time `json:"finishedAt"  orm:"finished_at"  description:"完成时间"`                                     // 完成时间
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`                                     // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`                                     // 更新时间
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   description:"删除时间"`                                     // 删除时间
}
