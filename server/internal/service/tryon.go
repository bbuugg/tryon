package service

import (
	"context"

	"server/internal/model"
)

type ITryOn interface {
	UploadFile(ctx context.Context, in model.TryOnUploadFileInput) (out *model.TryOnUploadFileOutput, err error)
	GetProviderOptions(ctx context.Context) (out *model.TryOnProviderCatalogOutput, err error)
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
