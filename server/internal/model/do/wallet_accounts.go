// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// WalletAccounts is the golang structure of table wallet_accounts for DAO operations like Where/Data.
type WalletAccounts struct {
	g.Meta    `orm:"table:wallet_accounts, do:true"`
	Id        any         // 主键ID
	UserId    any         // 用户 UUID
	Balance   any         // 当前余额（积分）
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	DeletedAt *gtime.Time // 删除时间
}
