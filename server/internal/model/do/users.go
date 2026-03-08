// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Users is the golang structure of table users for DAO operations like Where/Data.
type Users struct {
	g.Meta              `orm:"table:users, do:true"`
	Id                  any         //
	Uuid                any         // 用户 UUID（来自 Passport）
	Name                any         // 用户姓名
	Email               any         // 邮箱
	Avatar              any         // 头像地址
	IsDisabled          any         // 是否禁用：0否/1是
	AgreementAcceptedAt *gtime.Time // 同意隐私政策与免责声明时间
	CreatedAt           *gtime.Time // 创建时间
	UpdatedAt           *gtime.Time // 更新时间
	DeletedAt           *gtime.Time // 删除时间
}
