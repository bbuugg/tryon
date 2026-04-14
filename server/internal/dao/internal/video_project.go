// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// VideoProjectDao is the data access object for the table video_project.
type VideoProjectDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  VideoProjectColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// VideoProjectColumns defines and stores column names for the table video_project.
type VideoProjectColumns struct {
	Id              string // 主键ID
	ProjectNo       string // 项目编号
	UserId          string // 用户 UUID
	Name            string // 项目名称
	Description     string // 项目描述
	AspectRatio     string // 画幅比例: 16:9, 9:16, 1:1
	Status          string // 状态：draft/rendering/completed/failed
	TotalDurationMs string // 总时长(毫秒)
	CoverImageUrl   string // 项目封面
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
	DeletedAt       string // 删除时间
}

// videoProjectColumns holds the columns for the table video_project.
var videoProjectColumns = VideoProjectColumns{
	Id:              "id",
	ProjectNo:       "project_no",
	UserId:          "user_id",
	Name:            "name",
	Description:     "description",
	AspectRatio:     "aspect_ratio",
	Status:          "status",
	TotalDurationMs: "total_duration_ms",
	CoverImageUrl:   "cover_image_url",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	DeletedAt:       "deleted_at",
}

// NewVideoProjectDao creates and returns a new DAO object for table data access.
func NewVideoProjectDao(handlers ...gdb.ModelHandler) *VideoProjectDao {
	return &VideoProjectDao{
		group:    "default",
		table:    "video_project",
		columns:  videoProjectColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *VideoProjectDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *VideoProjectDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *VideoProjectDao) Columns() VideoProjectColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *VideoProjectDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *VideoProjectDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *VideoProjectDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
