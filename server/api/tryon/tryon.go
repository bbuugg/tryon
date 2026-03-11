// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package tryon

import (
	"context"

	v1 "server/api/tryon/v1"
)

type ITryonV1 interface {
	UploadFile(ctx context.Context, req *v1.UploadFileReq) (res *v1.UploadFileRes, err error)
	GetProviderOptions(ctx context.Context, req *v1.GetProviderOptionsReq) (res *v1.GetProviderOptionsRes, err error)
	GetProviderManageList(ctx context.Context, req *v1.GetProviderManageListReq) (res *v1.GetProviderManageListRes, err error)
	SaveProvider(ctx context.Context, req *v1.SaveProviderReq) (res *v1.SaveProviderRes, err error)
	DeleteProvider(ctx context.Context, req *v1.DeleteProviderReq) (res *v1.DeleteProviderRes, err error)
	GetModelManageList(ctx context.Context, req *v1.GetModelManageListReq) (res *v1.GetModelManageListRes, err error)
	SaveModel(ctx context.Context, req *v1.SaveModelReq) (res *v1.SaveModelRes, err error)
	DeleteModel(ctx context.Context, req *v1.DeleteModelReq) (res *v1.DeleteModelRes, err error)
	GetUserManageList(ctx context.Context, req *v1.GetUserManageListReq) (res *v1.GetUserManageListRes, err error)
	UpdateUserDisabled(ctx context.Context, req *v1.UpdateUserDisabledReq) (res *v1.UpdateUserDisabledRes, err error)
	UpdateUserPoints(ctx context.Context, req *v1.UpdateUserPointsReq) (res *v1.UpdateUserPointsRes, err error)
	GetTaskManageList(ctx context.Context, req *v1.GetTaskManageListReq) (res *v1.GetTaskManageListRes, err error)
	DeleteManageTask(ctx context.Context, req *v1.DeleteManageTaskReq) (res *v1.DeleteManageTaskRes, err error)
	CreateTask(ctx context.Context, req *v1.CreateTaskReq) (res *v1.CreateTaskRes, err error)
	DeleteTask(ctx context.Context, req *v1.DeleteTaskReq) (res *v1.DeleteTaskRes, err error)
	GetTaskDetail(ctx context.Context, req *v1.GetTaskDetailReq) (res *v1.GetTaskDetailRes, err error)
	GetPublicTaskDetail(ctx context.Context, req *v1.GetPublicTaskDetailReq) (res *v1.GetPublicTaskDetailRes, err error)
	GetPublicTaskList(ctx context.Context, req *v1.GetPublicTaskListReq) (res *v1.GetPublicTaskListRes, err error)
	UpdateTaskPublic(ctx context.Context, req *v1.UpdateTaskPublicReq) (res *v1.UpdateTaskPublicRes, err error)
	GetTaskList(ctx context.Context, req *v1.GetTaskListReq) (res *v1.GetTaskListRes, err error)
	GetMyWalletLedgerList(ctx context.Context, req *v1.GetMyWalletLedgerListReq) (res *v1.GetMyWalletLedgerListRes, err error)
	CallbackTask(ctx context.Context, req *v1.CallbackTaskReq) (res *v1.CallbackTaskRes, err error)
}
