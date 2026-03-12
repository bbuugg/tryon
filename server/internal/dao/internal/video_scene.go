// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// VideoSceneDao is the data access object for the table video_scene.
type VideoSceneDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  VideoSceneColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// VideoSceneColumns defines and stores column names for the table video_scene.
type VideoSceneColumns struct {
	Id            string // 主键ID
	SceneNo       string // 场景编号
	UserId        string // 用户 UUID
	ProjectNo     string // 所属项目编号
	Name          string // 场景名称
	Description   string // 场景详细描述
	CoverImageUrl string // 封面图地址
	Prompt        string // 场景提示词
	Tags          string // 标签，逗号分隔
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
	DeletedAt     string // 删除时间
}

// videoSceneColumns holds the columns for the table video_scene.
var videoSceneColumns = VideoSceneColumns{
	Id:            "id",
	SceneNo:       "scene_no",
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

// NewVideoSceneDao creates and returns a new DAO object for table data access.
func NewVideoSceneDao(handlers ...gdb.ModelHandler) *VideoSceneDao {
	return &VideoSceneDao{
		group:    "default",
		table:    "video_scene",
		columns:  videoSceneColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *VideoSceneDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *VideoSceneDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *VideoSceneDao) Columns() VideoSceneColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *VideoSceneDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *VideoSceneDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *VideoSceneDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
