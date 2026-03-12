// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// VideoCharacterDao is the data access object for the table video_character.
type VideoCharacterDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  VideoCharacterColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// VideoCharacterColumns defines and stores column names for the table video_character.
type VideoCharacterColumns struct {
	Id            string // 主键ID
	CharacterNo   string // 角色编号
	UserId        string // 用户 UUID
	ProjectNo     string // 所属项目编号
	Name          string // 角色名称
	Description   string // 角色详细描述
	CoverImageUrl string // 封面图地址
	Prompt        string // 角色提示词
	Tags          string // 标签，逗号分隔
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	DeletedAt     string // 删除时间
}

// videoCharacterColumns holds the columns for the table video_character.
var videoCharacterColumns = VideoCharacterColumns{
	Id:            "id",
	CharacterNo:   "character_no",
	UserId:        "user_id",
	ProjectNo:     "project_no",
	Name:          "name",
	Description:   "description",
	CoverImageUrl: "cover_image_url",
	Prompt:        "prompt",
	Tags:          "tags",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	DeletedAt:     "deleted_at",
}

// NewVideoCharacterDao creates and returns a new DAO object for table data access.
func NewVideoCharacterDao(handlers ...gdb.ModelHandler) *VideoCharacterDao {
	return &VideoCharacterDao{
		group:    "default",
		table:    "video_character",
		columns:  videoCharacterColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *VideoCharacterDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *VideoCharacterDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *VideoCharacterDao) Columns() VideoCharacterColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *VideoCharacterDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *VideoCharacterDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *VideoCharacterDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
