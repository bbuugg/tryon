// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// WalletAccounts is the golang structure for table wallet_accounts.
type WalletAccounts struct {
	Id        uint64      `json:"id"        orm:"id"         description:"主键ID"`     // 主键ID
	UserId    string      `json:"userId"    orm:"user_id"    description:"用户 UUID"`  // 用户 UUID
	Balance   int64       `json:"balance"   orm:"balance"    description:"当前余额（积分）"` // 当前余额（积分）
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`     // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`     // 更新时间
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:"删除时间"`     // 删除时间
}
