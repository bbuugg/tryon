package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type UsersColumns struct {
	Uuid      string
	Name      string
	Email     string
	Avatar    string
	CreatedAt string
	UpdatedAt string
}

type UsersDao struct {
	table   string
	group   string
	columns UsersColumns
}

var Users = NewUsersDao()

func NewUsersDao() *UsersDao {
	return &UsersDao{
		table: "users",
		group: "default",
		columns: UsersColumns{
			Uuid:      "uuid",
			Name:      "name",
			Email:     "email",
			Avatar:    "avatar",
			CreatedAt: "created_at",
			UpdatedAt: "updated_at",
		},
	}
}

func (dao *UsersDao) Table() string {
	return dao.table
}

func (dao *UsersDao) Columns() UsersColumns {
	return dao.columns
}

func (dao *UsersDao) Ctx(ctx context.Context) *gdb.Model {
	return g.DB(dao.group).Model(dao.table).Safe().Ctx(ctx)
}
