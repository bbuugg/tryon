// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserImage is the golang structure for table user_image.
type UserImage struct {
	Id          uint64      `json:"id"          orm:"id"          description:"主键ID"`               // 主键ID
	ImageNo     string      `json:"imageNo"     orm:"image_no"    description:"图片编号（UUID）"`         // 图片编号（UUID）
	UserId      string      `json:"userId"      orm:"user_id"     description:"上传用户 UUID"`          // 上传用户 UUID
	ImageType   string      `json:"imageType"   orm:"image_type"  description:"图片类型：model/garment"` // 图片类型：model/garment
	Title       string      `json:"title"       orm:"title"       description:"图片标题"`               // 图片标题
	Description string      `json:"description" orm:"description" description:"图片描述"`               // 图片描述
	FileName    string      `json:"fileName"    orm:"file_name"   description:"文件名"`                // 文件名
	FileUrl     string      `json:"fileUrl"     orm:"file_url"    description:"文件访问地址"`             // 文件访问地址
	IsPublic    uint        `json:"isPublic"    orm:"is_public"   description:"是否公开供他人使用：0否/1是"`    // 是否公开供他人使用：0否/1是
	UseCount    uint        `json:"useCount"    orm:"use_count"   description:"被使用次数"`              // 被使用次数
	PointsCost  uint        `json:"pointsCost"  orm:"points_cost" description:"使用所需积分，0=免费"`        // 使用所需积分，0=免费
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  description:"创建时间"`               // 创建时间
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  description:"更新时间"`               // 更新时间
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"  description:"删除时间"`               // 删除时间
}
