package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type AiTryOnAssetColumns struct {
	Id        string
	TaskId    string
	AssetType string
	FileName  string
	FileUrl   string
	Sort      string
	CreatedAt string
	UpdatedAt string
	DeletedAt string
}

type AiTryOnAssetDao struct {
	table   string
	group   string
	columns AiTryOnAssetColumns
}

var AiTryOnAsset = NewAiTryOnAssetDao()

func NewAiTryOnAssetDao() *AiTryOnAssetDao {
	return &AiTryOnAssetDao{
		table: "ai_try_on_asset",
		group: "default",
		columns: AiTryOnAssetColumns{
			Id:        "id",
			TaskId:    "task_id",
			AssetType: "asset_type",
			FileName:  "file_name",
			FileUrl:   "file_url",
			Sort:      "sort",
			CreatedAt: "created_at",
			UpdatedAt: "updated_at",
			DeletedAt: "deleted_at",
		},
	}
}

func (dao *AiTryOnAssetDao) Table() string {
	return dao.table
}

func (dao *AiTryOnAssetDao) Columns() AiTryOnAssetColumns {
	return dao.columns
}

func (dao *AiTryOnAssetDao) Ctx(ctx context.Context) *gdb.Model {
	return g.DB(dao.group).Model(dao.table).Safe().Ctx(ctx)
}
