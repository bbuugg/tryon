// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// WalletLedgerDao is the data access object for the table wallet_ledger.
type WalletLedgerDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  WalletLedgerColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// WalletLedgerColumns defines and stores column names for the table wallet_ledger.
type WalletLedgerColumns struct {
	Id            string // 主键ID
	OrderNo       string // 流水单号
	UserId        string // 用户 UUID
	ChangeType    string // 变动类型：register_bonus/invite_reward/task_deduct/task_refund
	Direction     string // 方向：credit 收入 / debit 支出
	Amount        string // 变动金额（绝对值）
	BalanceBefore string // 变动前余额
	BalanceAfter  string // 变动后余额
	BizType       string // 业务类型：register_bonus/invite_reward/try_on_task/admin_adjust
	BizId         string // 业务 ID
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	DeletedAt     string // 删除时间
}

// walletLedgerColumns holds the columns for the table wallet_ledger.
var walletLedgerColumns = WalletLedgerColumns{
	Id:            "id",
	OrderNo:       "order_no",
	UserId:        "user_id",
	ChangeType:    "change_type",
	Direction:     "direction",
	Amount:        "amount",
	BalanceBefore: "balance_before",
	BalanceAfter:  "balance_after",
	BizType:       "biz_type",
	BizId:         "biz_id",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	DeletedAt:     "deleted_at",
}

// NewWalletLedgerDao creates and returns a new DAO object for table data access.
func NewWalletLedgerDao(handlers ...gdb.ModelHandler) *WalletLedgerDao {
	return &WalletLedgerDao{
		group:    "default",
		table:    "wallet_ledger",
		columns:  walletLedgerColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *WalletLedgerDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *WalletLedgerDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *WalletLedgerDao) Columns() WalletLedgerColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *WalletLedgerDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *WalletLedgerDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *WalletLedgerDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
