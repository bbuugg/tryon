// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Users is the golang structure for table users.
type Users struct {
	Id                  uint64      `json:"id"        orm:"id"         description:""`                                   //
	Uuid                string      `json:"uuid"      orm:"uuid"       description:"用户 UUID（来自 Passport）"`               // 用户 UUID（来自 Passport）
	Name                string      `json:"name"      orm:"name"       description:"用户姓名"`                               // 用户姓名
	Email               string      `json:"email"     orm:"email"      description:"邮箱"`                                 // 邮箱
	Avatar              string      `json:"avatar"    orm:"avatar"     description:"头像地址"`                               // 头像地址
	IsDisabled          int         `json:"isDisabled" orm:"is_disabled" description:"是否禁用：0否/1是"`                       // 是否禁用：0否/1是
	AgreementAcceptedAt *gtime.Time `json:"agreementAcceptedAt" orm:"agreement_accepted_at" description:"同意隐私政策与免责声明时间"` // 同意隐私政策与免责声明时间
	CreatedAt           *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`                               // 创建时间
	UpdatedAt           *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`                               // 更新时间
	DeletedAt           *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"删除时间"`                               // 删除时间
}
