package service

import (
	"context"
	"server/internal/dto"
)

type ITryOn interface {
	UploadFile(ctx context.Context, in dto.TryOnUploadFileInput) (out *dto.TryOnUploadFileOutput, err error)
	GetProviderOptions(ctx context.Context) (out *dto.TryOnProviderCatalogOutput, err error)
	GetProviderManageList(ctx context.Context, in dto.TryOnProviderManageListInput) (out *dto.TryOnProviderManageListOutput, err error)
	SaveProvider(ctx context.Context, in dto.TryOnProviderSaveInput) (out *dto.TryOnProviderSaveOutput, err error)
	DeleteProvider(ctx context.Context, in dto.TryOnProviderDeleteInput) (out *dto.TryOnProviderDeleteOutput, err error)
	GetModelManageList(ctx context.Context, in dto.TryOnModelManageListInput) (out *dto.TryOnModelManageListOutput, err error)
	SaveModel(ctx context.Context, in dto.TryOnModelSaveInput) (out *dto.TryOnModelSaveOutput, err error)
	DeleteModel(ctx context.Context, in dto.TryOnModelDeleteInput) (out *dto.TryOnModelDeleteOutput, err error)
	GetUserManageList(ctx context.Context, in dto.TryOnUserManageListInput) (out *dto.TryOnUserManageListOutput, err error)
	UpdateUserDisabled(ctx context.Context, in dto.TryOnUpdateUserDisabledInput) (out *dto.TryOnUpdateUserDisabledOutput, err error)
	UpdateUserPoints(ctx context.Context, in dto.TryOnUpdateUserPointsInput) (out *dto.TryOnUpdateUserPointsOutput, err error)
	GetMyWalletLedgerList(ctx context.Context, in dto.TryOnWalletLedgerListInput) (out *dto.TryOnWalletLedgerListOutput, err error)
	GetTaskManageList(ctx context.Context, in dto.TryOnTaskManageListInput) (out *dto.TryOnTaskManageListOutput, err error)
	DeleteManageTask(ctx context.Context, in dto.TryOnTaskManageDeleteInput) (out *dto.TryOnTaskManageDeleteOutput, err error)
	CreateTask(ctx context.Context, in dto.TryOnTaskCreateInput) (out *dto.TryOnTaskCreateOutput, err error)
	DeleteTask(ctx context.Context, in dto.TryOnTaskDeleteInput) (out *dto.TryOnTaskDeleteOutput, err error)
	GetTaskDetail(ctx context.Context, in dto.TryOnTaskDetailInput) (out *dto.TryOnTaskDetailOutput, err error)
	GetPublicTaskDetail(ctx context.Context, in dto.TryOnPublicTaskDetailInput) (out *dto.TryOnTaskDetailOutput, err error)
	GetPublicTaskList(ctx context.Context, in dto.TryOnPublicTaskListInput) (out *dto.TryOnTaskListOutput, err error)
	UpdateTaskPublic(ctx context.Context, in dto.TryOnUpdateTaskPublicInput) (out *dto.TryOnUpdateTaskPublicOutput, err error)
	GetTaskList(ctx context.Context, in dto.TryOnTaskListInput) (out *dto.TryOnTaskListOutput, err error)
	CallbackTask(ctx context.Context, in dto.TryOnTaskCallbackInput) (out *dto.TryOnTaskCallbackOutput, err error)
}

var localTryOn ITryOn

func TryOn() ITryOn {
	if localTryOn == nil {
		panic("implement not found for interface ITryOn, forgot register?")
	}
	return localTryOn
}

func RegisterTryOn(i ITryOn) {
	localTryOn = i
}
