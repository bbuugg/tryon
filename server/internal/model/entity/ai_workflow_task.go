package entity

import "github.com/gogf/gf/v2/os/gtime"

// AiWorkflowTask is the golang structure for table ai_workflow_task.
type AiWorkflowTask struct {
	Id                  uint64      `json:"id" orm:"id"`
	TaskNo              string      `json:"taskNo" orm:"task_no"`
	UserId              string      `json:"userId" orm:"user_id"`
	Status              string      `json:"status" orm:"status"`
	TryOnTaskNo         string      `json:"tryOnTaskNo" orm:"try_on_task_no"`
	Prompt              string      `json:"prompt" orm:"prompt"`
	ProviderKey         string      `json:"providerKey" orm:"provider_key"`
	ModelKey            string      `json:"modelKey" orm:"model_key"`
	GarmentType         string      `json:"garmentType" orm:"garment_type"`
	FitPriority         string      `json:"fitPriority" orm:"fit_priority"`
	Strength            uint        `json:"strength" orm:"strength"`
	ModelImageName      string      `json:"modelImageName" orm:"model_image_name"`
	ModelImageUrl       string      `json:"modelImageUrl" orm:"model_image_url"`
	GarmentImageName    string      `json:"garmentImageName" orm:"garment_image_name"`
	GarmentImageUrl     string      `json:"garmentImageUrl" orm:"garment_image_url"`
	WorkflowSnapshotJson string     `json:"workflowSnapshotJson" orm:"workflow_snapshot_json"`
	CompiledPlanJson    string      `json:"compiledPlanJson" orm:"compiled_plan_json"`
	IsPublic            uint        `json:"isPublic" orm:"is_public"`
	CreatedAt           *gtime.Time `json:"createdAt" orm:"created_at"`
	UpdatedAt           *gtime.Time `json:"updatedAt" orm:"updated_at"`
	DeletedAt           *gtime.Time `json:"deletedAt" orm:"deleted_at"`
}