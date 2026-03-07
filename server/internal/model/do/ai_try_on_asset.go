// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AiTryOnAsset is the golang structure of table ai_try_on_asset for DAO operations like Where/Data.
type AiTryOnAsset struct {
	g.Meta    `orm:"table:ai_try_on_asset, do:true"`
	Id        any         // 主键ID
	TaskId    any         // 任务ID
	AssetType any         // 素材类型：model/garment/result
	FileName  any         // 文件名
	FileUrl   any         // 文件地址
	Sort      any         // 排序值
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 删除时间
}
