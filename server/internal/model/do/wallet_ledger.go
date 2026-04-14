// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// WalletLedger is the golang structure of table wallet_ledger for DAO operations like Where/Data.
type WalletLedger struct {
	g.Meta        `orm:"table:wallet_ledger, do:true"`
	Id            any         // 主键ID
	OrderNo       any         // 流水单号
	UserId        any         // 用户 UUID
	ChangeType    any         // 变动类型：register_bonus/invite_reward/task_deduct/task_refund
	Direction     any         // 方向：credit 收入 / debit 支出
	Amount        any         // 变动金额（绝对值）
	BalanceBefore any         // 变动前余额
	BalanceAfter  any         // 变动后余额
	BizType       any         // 业务类型：register_bonus/invite_reward/try_on_task/admin_adjust
	BizId         any         // 业务 ID
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
	DeletedAt     *gtime.Time // 删除时间
}
