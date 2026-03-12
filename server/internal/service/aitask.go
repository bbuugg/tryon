package service

import (
	"context"
	"server/internal/model/entity"
)

type IAiTask interface {
	CreateTask(ctx context.Context, taskType string, userId string, params interface{}) (taskNo string, err error)
	CreateTaskRecord(ctx context.Context, taskType string, userId string, params interface{}) (taskNo string, err error)
	PublishTask(ctx context.Context, taskNo string) error
	GetTask(ctx context.Context, taskNo string) (*entity.AiTask, error)
	UpdateTaskStatus(ctx context.Context, taskNo string, status string, result interface{}, failReason string) error
}

var localAiTask IAiTask

func AiTask() IAiTask {
	if localAiTask == nil {
		panic("implement not found for interface IAiTask, did you forget to register it?")
	}
	return localAiTask
}

func RegisterAiTask(i IAiTask) {
	localAiTask = i
}
