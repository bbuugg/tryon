package workflow

import (
	"context"

	v1 "server/api/workflow/v1"
)

type IWorkflowV1 interface {
	UploadFile(ctx context.Context, req *v1.UploadFileReq) (res *v1.UploadFileRes, err error)
	GetProviderOptions(ctx context.Context, req *v1.GetProviderOptionsReq) (res *v1.GetProviderOptionsRes, err error)
	CreateTask(ctx context.Context, req *v1.CreateTaskReq) (res *v1.CreateTaskRes, err error)
	GetTaskDetail(ctx context.Context, req *v1.GetTaskDetailReq) (res *v1.GetTaskDetailRes, err error)
	GetPublicTaskDetail(ctx context.Context, req *v1.GetPublicTaskDetailReq) (res *v1.GetPublicTaskDetailRes, err error)
}