package aitask

import (
	"context"
	"server/internal/model/entity"
)

type TaskRequest struct {
	Type        string
	TaskNo      string
	Prompt      string
	Negative    string
	ExtraParams map[string]interface{}
	
	// Legacy context for specific adapters
	TryOnTask  *entity.AiTryOnTask
	VideoShot  *entity.VideoShot
}

type TaskResult struct {
	TaskID        string
	Status        string
	ResultURL     string
	ResultName    string
	ResultSummary string
	Finished      bool
	Error         error
}

type AiConnector interface {
	Generate(ctx context.Context, req *TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*TaskResult, error)
	GetStatus(ctx context.Context, taskID string, provider *entity.AiProvider) (*TaskResult, error)
}
