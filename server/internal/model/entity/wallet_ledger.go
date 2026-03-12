// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// WalletLedger is the golang structure for table wallet_ledger.
type WalletLedger struct {
	Id            uint64      `json:"id"            orm:"id"             description:"主键ID"`                                                       // 主键ID
	OrderNo       string      `json:"orderNo"       orm:"order_no"       description:"流水单号"`                                                       // 流水单号
	UserId        string      `json:"userId"        orm:"user_id"        description:"用户 UUID"`                                                    // 用户 UUID
	ChangeType    string      `json:"changeType"    orm:"change_type"    description:"变动类型：register_bonus/invite_reward/task_deduct/task_refund"`  // 变动类型：register_bonus/invite_reward/task_deduct/task_refund
	Direction     string      `json:"direction"     orm:"direction"      description:"方向：credit 收入 / debit 支出"`                                    // 方向：credit 收入 / debit 支出
	Amount        int64       `json:"amount"        orm:"amount"         description:"变动金额（绝对值）"`                                                  // 变动金额（绝对值）
	BalanceBefore int64       `json:"balanceBefore" orm:"balance_before" description:"变动前余额"`                                                      // 变动前余额
	BalanceAfter  int64       `json:"balanceAfter"  orm:"balance_after"  description:"变动后余额"`                                                      // 变动后余额
	BizType       string      `json:"bizType"       orm:"biz_type"       description:"业务类型：register_bonus/invite_reward/try_on_task/admin_adjust"` // 业务类型：register_bonus/invite_reward/try_on_task/admin_adjust
	BizId         string      `json:"bizId"         orm:"biz_id"         description:"业务 ID"`                                                      // 业务 ID
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`                                                       // 创建时间
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间"`                                                       // 更新时间
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"     description:"删除时间"`                                                       // 删除时间
}
