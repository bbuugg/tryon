package entity

import "github.com/gogf/gf/v2/os/gtime"

type AiTryOnTask struct {
	Id               int64       `json:"id" orm:"id"`
	TaskNo           string      `json:"taskNo" orm:"task_no"`
	UserId           int64       `json:"userId" orm:"user_id"`
	Status           string      `json:"status" orm:"status"`
	Prompt           string      `json:"prompt" orm:"prompt"`
	ProviderKey      string      `json:"providerKey" orm:"provider_key"`
	ModelKey         string      `json:"modelKey" orm:"model_key"`
	GarmentType      string      `json:"garmentType" orm:"garment_type"`
	FitPriority      string      `json:"fitPriority" orm:"fit_priority"`
	Strength         int         `json:"strength" orm:"strength"`
	ModelImageName   string      `json:"modelImageName" orm:"model_image_name"`
	ModelImageUrl    string      `json:"modelImageUrl" orm:"model_image_url"`
	GarmentImageName string      `json:"garmentImageName" orm:"garment_image_name"`
	GarmentImageUrl  string      `json:"garmentImageUrl" orm:"garment_image_url"`
	ResultImageName  string      `json:"resultImageName" orm:"result_image_name"`
	ResultImageUrl   string      `json:"resultImageUrl" orm:"result_image_url"`
	ResultSummary    string      `json:"resultSummary" orm:"result_summary"`
	FailReason       string      `json:"failReason" orm:"fail_reason"`
	FinishedAt       *gtime.Time `json:"finishedAt" orm:"finished_at"`
	CreatedAt        *gtime.Time `json:"createdAt" orm:"created_at"`
	UpdatedAt        *gtime.Time `json:"updatedAt" orm:"updated_at"`
	DeletedAt        *gtime.Time `json:"deletedAt" orm:"deleted_at"`
}
