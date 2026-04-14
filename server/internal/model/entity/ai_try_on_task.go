// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AiTryOnTask is the golang structure for table ai_try_on_task.
type AiTryOnTask struct {
	Id               uint64      `json:"id"               orm:"id"                 description:"主键ID"`                                     // 主键ID
	TaskNo           string      `json:"taskNo"           orm:"task_no"            description:"任务编号"`                                     // 任务编号
	UserId           string      `json:"userId"           orm:"user_id"            description:"用户 UUID"`                                  // 用户 UUID
	Status           string      `json:"status"           orm:"status"             description:"任务状态：pending/processing/succeeded/failed"` // 任务状态：pending/processing/succeeded/failed
	Prompt           string      `json:"prompt"           orm:"prompt"             description:"试衣提示词"`                                    // 试衣提示词
	ProviderKey      string      `json:"providerKey"      orm:"provider_key"       description:"服务商标识"`                                    // 服务商标识
	ModelKey         string      `json:"modelKey"         orm:"model_key"          description:"模型标识"`                                     // 模型标识
	GarmentType      string      `json:"garmentType"      orm:"garment_type"       description:"服装类型"`                                     // 服装类型
	FitPriority      string      `json:"fitPriority"      orm:"fit_priority"       description:"试衣优先策略"`                                   // 试衣优先策略
	Strength         uint        `json:"strength"         orm:"strength"           description:"服装保留强度，范围0-100"`                           // 服装保留强度，范围0-100
	ModelImageName   string      `json:"modelImageName"   orm:"model_image_name"   description:"模特图文件名"`                                   // 模特图文件名
	ModelImageUrl    string      `json:"modelImageUrl"    orm:"model_image_url"    description:"模特图地址"`                                    // 模特图地址
	ModelImageNo     string      `json:"modelImageNo"     orm:"model_image_no"     description:"使用的他人模特图编号，空=自己上传"`                        // 使用的他人模特图编号，空=自己上传
	GarmentImageName string      `json:"garmentImageName" orm:"garment_image_name" description:"服饰图文件名"`                                   // 服饰图文件名
	GarmentImageUrl  string      `json:"garmentImageUrl"  orm:"garment_image_url"  description:"服饰图地址"`                                    // 服饰图地址
	ResultImageName  string      `json:"resultImageName"  orm:"result_image_name"  description:"结果图文件名"`                                   // 结果图文件名
	ResultImageUrl   string      `json:"resultImageUrl"   orm:"result_image_url"   description:"结果图地址"`                                    // 结果图地址
	ResultSummary    string      `json:"resultSummary"    orm:"result_summary"     description:"结果摘要"`                                     // 结果摘要
	FailReason       string      `json:"failReason"       orm:"fail_reason"        description:"失败原因"`                                     // 失败原因
	IsPublic         uint        `json:"isPublic"         orm:"is_public"          description:"是否公开分享：0否/1是"`                             // 是否公开分享：0否/1是
	FinishedAt       *gtime.Time `json:"finishedAt"       orm:"finished_at"        description:"完成时间"`                                     // 完成时间
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"         description:"创建时间"`                                     // 创建时间
	UpdatedAt        *gtime.Time `json:"updatedAt"        orm:"updated_at"         description:"更新时间"`                                     // 更新时间
	DeletedAt        *gtime.Time `json:"deletedAt"        orm:"deleted_at"         description:"删除时间"`                                     // 删除时间
}
