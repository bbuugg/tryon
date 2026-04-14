package service

import (
	"context"
	"server/internal/dto"
)

type IWorkflow interface {
	UploadFile(ctx context.Context, in dto.WorkflowUploadFileInput) (out *dto.WorkflowUploadFileOutput, err error)
	GetProviderOptions(ctx context.Context) (out *dto.WorkflowProviderCatalogOutput, err error)
	SaveDefinition(ctx context.Context, in dto.WorkflowDefinitionSaveInput) (out *dto.WorkflowDefinitionSaveOutput, err error)
	CreateRun(ctx context.Context, in dto.WorkflowRunCreateInput) (out *dto.WorkflowRunCreateOutput, err error)
	GetRunDetail(ctx context.Context, in dto.WorkflowRunDetailInput) (out *dto.WorkflowRunDetailOutput, err error)
	GetPublicRunDetail(ctx context.Context, in dto.WorkflowPublicRunDetailInput) (out *dto.WorkflowRunDetailOutput, err error)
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
