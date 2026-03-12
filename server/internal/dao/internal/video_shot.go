// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// VideoShotDao is the data access object for the table video_shot.
type VideoShotDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  VideoShotColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// VideoShotColumns defines and stores column names for the table video_shot.
type VideoShotColumns struct {
	Id               string // 主键ID
	ShotNo           string // 镜头编号
	ProjectNo        string // 所属项目编号
	Name             string // 镜头名称
	FrameMs          string // 镜头起始时间(毫秒)
	DurationMs       string // 镜头持续时长(毫秒)
	CharacterNo      string // 关联角色编号
	SceneNo          string // 关联场景编号
	Lens             string // 镜头类型: wide, medium, close_up
	CameraMovement   string // 机位运动描述
	Prompt           string // 镜头画面提示词
	Narration        string // 旁白/文案
	SnapshotStatus   string // 快照状态: idle/pending/succeeded/failed
	SnapshotImageUrl string // 生成的快照图片地址
	SnapshotTaskId   string // 快照任务ID
	SortOrder        string // 排序值
	CreatedAt        string // 创建时间
	UpdatedAt        string // 更新时间
	DeletedAt        string // 删除时间
}

// videoShotColumns holds the columns for the table video_shot.
var videoShotColumns = VideoShotColumns{
	Id:               "id",
	ShotNo:           "shot_no",
	ProjectNo:        "project_no",
	Name:             "name",
	FrameMs:          "frame_ms",
	DurationMs:       "duration_ms",
	CharacterNo:      "character_no",
	SceneNo:          "scene_no",
	Lens:             "lens",
	CameraMovement:   "camera_movement",
	Prompt:           "prompt",
	Narration:        "narration",
	SnapshotStatus:   "snapshot_status",
	SnapshotImageUrl: "snapshot_image_url",
	SnapshotTaskId:   "snapshot_task_id",
	SortOrder:        "sort_order",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
	DeletedAt:        "deleted_at",
}

// NewVideoShotDao creates and returns a new DAO object for table data access.
func NewVideoShotDao(handlers ...gdb.ModelHandler) *VideoShotDao {
	return &VideoShotDao{
		group:    "default",
		table:    "video_shot",
		columns:  videoShotColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *VideoShotDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *VideoShotDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *VideoShotDao) Columns() VideoShotColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *VideoShotDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *VideoShotDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *VideoShotDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
