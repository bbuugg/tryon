// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserImage is the golang structure of table user_image for DAO operations like Where/Data.
type UserImage struct {
	g.Meta      `orm:"table:user_image, do:true"`
	Id          any         // 主键ID
	ImageNo     any         // 图片编号（UUID）
	UserId      any         // 上传用户 UUID
	ImageType   any         // 图片类型：model/garment
	Title       any         // 图片标题
	Description any         // 图片描述
	FileName    any         // 文件名
	FileUrl     any         // 文件访问地址
	IsPublic    any         // 是否公开供他人使用：0否/1是
	UseCount    any         // 被使用次数
	PointsCost  any         // 使用所需积分，0=免费
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	DeletedAt   *gtime.Time // 删除时间
}
