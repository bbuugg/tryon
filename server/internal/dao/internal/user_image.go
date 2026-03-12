// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserImageDao is the data access object for the table user_image.
type UserImageDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserImageColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserImageColumns defines and stores column names for the table user_image.
type UserImageColumns struct {
	Id          string // 主键ID
	ImageNo     string // 图片编号（UUID）
	UserId      string // 上传用户 UUID
	ImageType   string // 图片类型：model/garment
	Title       string // 图片标题
	Description string // 图片描述
	FileName    string // 文件名
	FileUrl     string // 文件访问地址
	IsPublic    string // 是否公开供他人使用：0否/1是
	UseCount    string // 被使用次数
	PointsCost  string // 使用所需积分，0=免费
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
	DeletedAt   string // 删除时间
}

// userImageColumns holds the columns for the table user_image.
var userImageColumns = UserImageColumns{
	Id:          "id",
	ImageNo:     "image_no",
	UserId:      "user_id",
	ImageType:   "image_type",
	Title:       "title",
	Description: "description",
	FileName:    "file_name",
	FileUrl:     "file_url",
	IsPublic:    "is_public",
	UseCount:    "use_count",
	PointsCost:  "points_cost",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewUserImageDao creates and returns a new DAO object for table data access.
func NewUserImageDao(handlers ...gdb.ModelHandler) *UserImageDao {
	return &UserImageDao{
		group:    "default",
		table:    "user_image",
		columns:  userImageColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserImageDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserImageDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserImageDao) Columns() UserImageColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserImageDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserImageDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserImageDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
