// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// VideoCharacter is the golang structure for table video_character.
type VideoCharacter struct {
	Id            uint64      `json:"id"            orm:"id"              description:"主键ID"`    // 主键ID
	CharacterNo   string      `json:"characterNo"   orm:"character_no"    description:"角色编号"`    // 角色编号
	UserId        string      `json:"userId"        orm:"user_id"         description:"用户 UUID"` // 用户 UUID
	ProjectNo     string      `json:"projectNo"     orm:"project_no"      description:"所属项目编号"`  // 所属项目编号
	Name          string      `json:"name"          orm:"name"            description:"角色名称"`    // 角色名称
	Description   string      `json:"description"   orm:"description"     description:"角色详细描述"`  // 角色详细描述
	CoverImageUrl string      `json:"coverImageUrl" orm:"cover_image_url" description:"封面图地址"`   // 封面图地址
	Prompt        string      `json:"prompt"        orm:"prompt"          description:"角色提示词"`   // 角色提示词
	Tags          string      `json:"tags"          orm:"tags"            description:"标签，逗号分隔"` // 标签，逗号分隔
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"      description:"创建时间"`    // 创建时间
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"      description:"更新时间"`    // 更新时间
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"      description:"删除时间"`    // 删除时间
}
