package entity

import "github.com/gogf/gf/v2/os/gtime"

type AiWorkflow struct {
	Id          uint64      `json:"id" orm:"id"`
	WorkflowNo  string      `json:"workflowNo" orm:"workflow_no"`
	UserId      string      `json:"userId" orm:"user_id"`
	Name        string      `json:"name" orm:"name"`
	Description string      `json:"description" orm:"description"`
	Category    string      `json:"category" orm:"category"`
	Status      string      `json:"status" orm:"status"`
	CreatedAt   *gtime.Time `json:"createdAt" orm:"created_at"`
	UpdatedAt   *gtime.Time `json:"updatedAt" orm:"updated_at"`
	DeletedAt   *gtime.Time `json:"deletedAt" orm:"deleted_at"`
}