// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiProvider is the golang structure of table ai_provider for DAO operations like Where/Data.
type AiProvider struct {
	g.Meta       `orm:"table:ai_provider, do:true"`
	Id           any         // 主键ID
	ProviderKey  any         // 服务商标识，如 openai
	AdapterKey   any         // 适配器标识，如 openai
	ProviderName any         // 服务商名称
	Description  any         // 服务商描述
	Status       any         // 状态：0禁用/1启用
	Sort         any         // 排序值，越小越靠前
	ConfigJson   any         // 扩展配置JSON
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
	DeletedAt    *gtime.Time // 删除时间
}
