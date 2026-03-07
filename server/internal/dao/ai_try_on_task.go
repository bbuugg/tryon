package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type AiTryOnTaskColumns struct {
	Id               string
	TaskNo           string
	UserId           string
	Status           string
	Prompt           string
	ProviderKey      string
	ModelKey         string
	GarmentType      string
	FitPriority      string
	Strength         string
	ModelImageName   string
	ModelImageUrl    string
	GarmentImageName string
	GarmentImageUrl  string
	ResultImageName  string
	ResultImageUrl   string
	ResultSummary    string
	FailReason       string
	FinishedAt       string
	CreatedAt        string
	UpdatedAt        string
	DeletedAt        string
}

type AiTryOnTaskDao struct {
	table   string
	group   string
	columns AiTryOnTaskColumns
}

var AiTryOnTask = NewAiTryOnTaskDao()

func NewAiTryOnTaskDao() *AiTryOnTaskDao {
	return &AiTryOnTaskDao{
		table: "ai_try_on_task",
		group: "default",
		columns: AiTryOnTaskColumns{
			Id:               "id",
			TaskNo:           "task_no",
			UserId:           "user_id",
			Status:           "status",
			Prompt:           "prompt",
			ProviderKey:      "provider_key",
			ModelKey:         "model_key",
			GarmentType:      "garment_type",
			FitPriority:      "fit_priority",
			Strength:         "strength",
			ModelImageName:   "model_image_name",
			ModelImageUrl:    "model_image_url",
			GarmentImageName: "garment_image_name",
			GarmentImageUrl:  "garment_image_url",
			ResultImageName:  "result_image_name",
			ResultImageUrl:   "result_image_url",
			ResultSummary:    "result_summary",
			FailReason:       "fail_reason",
			FinishedAt:       "finished_at",
			CreatedAt:        "created_at",
			UpdatedAt:        "updated_at",
			DeletedAt:        "deleted_at",
		},
	}
}

func (dao *AiTryOnTaskDao) Table() string {
	return dao.table
}

func (dao *AiTryOnTaskDao) Columns() AiTryOnTaskColumns {
	return dao.columns
}

func (dao *AiTryOnTaskDao) Ctx(ctx context.Context) *gdb.Model {
	return g.DB(dao.group).Model(dao.table).Safe().Ctx(ctx)
}
