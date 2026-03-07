package tryon

import (
	"context"

	v1 "server/api/tryon/v1"
)

type ITryOnV1 interface {
	UploadFile(ctx context.Context, req *v1.UploadFileReq) (res *v1.UploadFileRes, err error)
	GetProviderOptions(ctx context.Context, req *v1.GetProviderOptionsReq) (res *v1.GetProviderOptionsRes, err error)
	CreateTask(ctx context.Context, req *v1.CreateTaskReq) (res *v1.CreateTaskRes, err error)
	GetTaskDetail(ctx context.Context, req *v1.GetTaskDetailReq) (res *v1.GetTaskDetailRes, err error)
	GetTaskList(ctx context.Context, req *v1.GetTaskListReq) (res *v1.GetTaskListRes, err error)
	CallbackTask(ctx context.Context, req *v1.CallbackTaskReq) (res *v1.CallbackTaskRes, err error)
}
