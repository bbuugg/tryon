// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AiTryOnAsset is the golang structure for table ai_try_on_asset.
type AiTryOnAsset struct {
	Id        uint64      `json:"id"        orm:"id"         description:"主键ID"`                      // 主键ID
	TaskId    uint64      `json:"taskId"    orm:"task_id"    description:"任务ID"`                      // 任务ID
	AssetType string      `json:"assetType" orm:"asset_type" description:"素材类型：model/garment/result"` // 素材类型：model/garment/result
	FileName  string      `json:"fileName"  orm:"file_name"  description:"文件名"`                       // 文件名
	FileUrl   string      `json:"fileUrl"   orm:"file_url"   description:"文件地址"`                      // 文件地址
	Sort      int         `json:"sort"      orm:"sort"       description:"排序值"`                       // 排序值
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                      // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                      // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"删除时间"`                      // 删除时间
}
