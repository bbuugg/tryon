// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AiProvider is the golang structure for table ai_provider.
type AiProvider struct {
	Id           uint64      `json:"id"           orm:"id"            description:"主键ID"`           // 主键ID
	ProviderKey  string      `json:"providerKey"  orm:"provider_key"  description:"服务商标识，如 openai"` // 服务商标识，如 openai
	AdapterKey   string      `json:"adapterKey"   orm:"adapter_key"   description:"适配器标识，如 openai"` // 适配器标识，如 openai
	ProviderName string      `json:"providerName" orm:"provider_name" description:"服务商名称"`          // 服务商名称
	Description  string      `json:"description"  orm:"description"   description:"服务商描述"`          // 服务商描述
	Status       int         `json:"status"       orm:"status"        description:"状态：0禁用/1启用"`     // 状态：0禁用/1启用
	Sort         int         `json:"sort"         orm:"sort"          description:"排序值，越小越靠前"`      // 排序值，越小越靠前
	ConfigJson   string      `json:"configJson"   orm:"config_json"   description:"扩展配置JSON"`       // 扩展配置JSON
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`           // 创建时间
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`           // 更新时间
	DeletedAt    *gtime.Time `json:"deletedAt"    orm:"deleted_at"    description:"删除时间"`           // 删除时间
}
