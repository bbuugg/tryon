package service

import (
	"context"
	"server/internal/dto"
)

type IWorkflow interface {
	UploadFile(ctx context.Context, in dto.WorkflowUploadFileInput) (out *dto.WorkflowUploadFileOutput, err error)
	GetProviderOptions(ctx context.Context) (out *dto.WorkflowProviderCatalogOutput, err error)
	CreateTask(ctx context.Context, in dto.WorkflowTaskCreateInput) (out *dto.WorkflowTaskCreateOutput, err error)
	GetTaskDetail(ctx context.Context, in dto.WorkflowTaskDetailInput) (out *dto.WorkflowTaskDetailOutput, err error)
	GetPublicTaskDetail(ctx context.Context, in dto.WorkflowPublicTaskDetailInput) (out *dto.WorkflowTaskDetailOutput, err error)
}

var localWorkflow IWorkflow

func Workflow() IWorkflow {
	if localWorkflow == nil {
		panic("implement not found for interface IWorkflow, forgot register?")
	}
	return localWorkflow
}

func RegisterWorkflow(i IWorkflow) {
	localWorkflow = i
}