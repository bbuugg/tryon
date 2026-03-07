package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type WalletAccountsColumns struct {
	Id        string
	UserId    string
	Balance   string
	CreatedAt string
	UpdatedAt string
}

type WalletAccountsDao struct {
	table   string
	group   string
	columns WalletAccountsColumns
}

var WalletAccounts = NewWalletAccountsDao()

func NewWalletAccountsDao() *WalletAccountsDao {
	return &WalletAccountsDao{
		table: "wallet_accounts",
		group: "default",
		columns: WalletAccountsColumns{
			Id:        "id",
			UserId:    "user_id",
			Balance:   "balance",
			CreatedAt: "created_at",
			UpdatedAt: "updated_at",
		},
	}
}

func (dao *WalletAccountsDao) Table() string {
	return dao.table
}

func (dao *WalletAccountsDao) Columns() WalletAccountsColumns {
	return dao.columns
}

func (dao *WalletAccountsDao) Ctx(ctx context.Context) *gdb.Model {
	return g.DB(dao.group).Model(dao.table).Safe().Ctx(ctx)
}
