package entity

import "github.com/gogf/gf/v2/os/gtime"

type AiTryOnAsset struct {
	Id        int64       `json:"id" orm:"id"`
	TaskId    int64       `json:"taskId" orm:"task_id"`
	AssetType string      `json:"assetType" orm:"asset_type"`
	FileName  string      `json:"fileName" orm:"file_name"`
	FileUrl   string      `json:"fileUrl" orm:"file_url"`
	Sort      int         `json:"sort" orm:"sort"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at"`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at"`
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at"`
}
