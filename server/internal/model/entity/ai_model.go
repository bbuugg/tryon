// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AiModel is the golang structure for table ai_model.
type AiModel struct {
	Id          uint64      `json:"id"          orm:"id"          description:"主键ID"`                             // 主键ID
	ProviderId  uint64      `json:"providerId"  orm:"provider_id" description:"服务商ID"`                            // 服务商ID
	ModelKey    string      `json:"modelKey"    orm:"model_key"   description:"模型标识，如 v3"`                        // 模型标识，如 v3
	ModelName   string      `json:"modelName"   orm:"model_name"  description:"模型名称"`                             // 模型名称
	Description string      `json:"description" orm:"description" description:"模型描述"`                             // 模型描述
	Capability  string      `json:"capability"  orm:"capability"  description:"能力类型，如 image-edit/image-generate"` // 能力类型，如 image-edit/image-generate
	Status      int         `json:"status"      orm:"status"      description:"状态：0禁用/1启用"`                       // 状态：0禁用/1启用
	IsDefault   int         `json:"isDefault"   orm:"is_default"  description:"是否默认模型：0否/1是"`                     // 是否默认模型：0否/1是
	Sort        int         `json:"sort"        orm:"sort"        description:"排序值，越小越靠前"`                        // 排序值，越小越靠前
	ConfigJson  string      `json:"configJson"  orm:"config_json" description:"扩展配置JSON"`                         // 扩展配置JSON
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`                             // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间"`                             // 更新时间
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"  description:"删除时间"`                             // 删除时间
}
