package service

import (
	"context"

	"server/internal/model"
)

type ITryOn interface {
	UploadFile(ctx context.Context, in model.TryOnUploadFileInput) (out *model.TryOnUploadFileOutput, err error)
	GetProviderOptions(ctx context.Context) (out *model.TryOnProviderCatalogOutput, err error)
	GetProviderManageList(ctx context.Context, in model.TryOnProviderManageListInput) (out *model.TryOnProviderManageListOutput, err error)
	SaveProvider(ctx context.Context, in model.TryOnProviderSaveInput) (out *model.TryOnProviderSaveOutput, err error)
	DeleteProvider(ctx context.Context, in model.TryOnProviderDeleteInput) (out *model.TryOnProviderDeleteOutput, err error)
	GetModelManageList(ctx context.Context, in model.TryOnModelManageListInput) (out *model.TryOnModelManageListOutput, err error)
	SaveModel(ctx context.Context, in model.TryOnModelSaveInput) (out *model.TryOnModelSaveOutput, err error)
	DeleteModel(ctx context.Context, in model.TryOnModelDeleteInput) (out *model.TryOnModelDeleteOutput, err error)
	CreateTask(ctx context.Context, in model.TryOnTaskCreateInput) (out *model.TryOnTaskCreateOutput, err error)
	GetTaskDetail(ctx context.Context, in model.TryOnTaskDetailInput) (out *model.TryOnTaskDetailOutput, err error)
	GetTaskList(ctx context.Context, in model.TryOnTaskListInput) (out *model.TryOnTaskListOutput, err error)
	CallbackTask(ctx context.Context, in model.TryOnTaskCallbackInput) (out *model.TryOnTaskCallbackOutput, err error)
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
