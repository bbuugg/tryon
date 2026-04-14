// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiModel is the golang structure of table ai_model for DAO operations like Where/Data.
type AiModel struct {
	g.Meta      `orm:"table:ai_model, do:true"`
	Id          any         // 主键ID
	ProviderId  any         // 服务商ID
	ModelKey    any         // 模型标识，如 v3
	ModelName   any         // 模型名称
	Description any         // 模型描述
	Capability  any         // 能力类型，如 image-edit/image-generate
	Status      any         // 状态：0禁用/1启用
	IsDefault   any         // 是否默认模型：0否/1是
	Sort        any         // 排序值，越小越靠前
	ConfigJson  any         // 扩展配置JSON
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	DeletedAt   *gtime.Time // 删除时间
}
