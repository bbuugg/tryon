// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package workflow

import (
	"context"

	"server/api/workflow/v1"
)

type IWorkflowV1 interface {
	UploadFile(ctx context.Context, req *v1.UploadFileReq) (res *v1.UploadFileRes, err error)
	GetProviderOptions(ctx context.Context, req *v1.GetProviderOptionsReq) (res *v1.GetProviderOptionsRes, err error)
	SaveDefinition(ctx context.Context, req *v1.SaveDefinitionReq) (res *v1.SaveDefinitionRes, err error)
	CreateRun(ctx context.Context, req *v1.CreateRunReq) (res *v1.CreateRunRes, err error)
	CreateTask(ctx context.Context, req *v1.CreateTaskReq) (res *v1.CreateTaskRes, err error)
	GetRunDetail(ctx context.Context, req *v1.GetRunDetailReq) (res *v1.GetRunDetailRes, err error)
	GetTaskDetail(ctx context.Context, req *v1.GetTaskDetailReq) (res *v1.GetTaskDetailRes, err error)
	GetPublicRunDetail(ctx context.Context, req *v1.GetPublicRunDetailReq) (res *v1.GetPublicRunDetailRes, err error)
	GetPublicTaskDetail(ctx context.Context, req *v1.GetPublicTaskDetailReq) (res *v1.GetPublicTaskDetailRes, err error)
}
