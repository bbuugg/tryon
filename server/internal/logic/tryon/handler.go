package tryon

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/dto"
	"server/internal/logic/aitask"
	"server/internal/model/entity"
	"server/internal/service"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
)

func init() {
	aitask.RegisterTaskHandler(consts.AiTaskTypeImageTryOn, HandleAiTask)
}

// HandleAiTask is the entry point for aitask worker to process try-on tasks.
func HandleAiTask(ctx context.Context, taskNo string) error {
	return processTaskByNo(ctx, taskNo)
}

func processTaskByNo(ctx context.Context, taskNo string) error {
	task, err := loadTryOnTaskByNo(ctx, taskNo)
	if err != nil {
		return err
	}
	if task == nil || task.Id == 0 {
		return gerror.New("试衣任务不存在")
	}
	aiTask, err := service.AiTask().GetTask(ctx, taskNo)
	if err != nil {
		return err
	}
	if aiTask != nil && (aiTask.Status == consts.TryOnTaskStatusSucceeded || aiTask.Status == consts.TryOnTaskStatusFailed) {
		return nil
	}

	provider, modelItem, err := resolveProviderModel(ctx, task.ProviderKey, task.ModelKey)
	if err != nil {
		return aitask.WrapTaskError(err, task.TaskNo)
	}

	_, err = service.TryOn().CallbackTask(ctx, dto.TryOnTaskCallbackInput{
		TaskId:        int64(task.Id),
		Status:        consts.TryOnTaskStatusProcessing,
		ResultSummary: fmt.Sprintf("已接单，正在调用 %s/%s 执行试衣生成流程...", provider.Provider.ProviderKey, modelItem.ModelKey),
	})
	if err != nil {
		return aitask.WrapTaskError(err, task.TaskNo)
	}

	// Build the prompt using the try-on prompt builder
	prompt := buildTryOnPrompt(task)

	result, err := aitask.Execute(ctx, &aitask.TaskRequest{
		Type:   consts.AiTaskTypeImageTryOn,
		TaskNo: task.TaskNo,
		Prompt: prompt,
		ExtraParams: map[string]interface{}{
			"modelImageUrl":    task.ModelImageUrl,
			"modelImageName":   task.ModelImageName,
			"garmentImageUrl":  task.GarmentImageUrl,
			"garmentImageName": task.GarmentImageName,
		},
	}, provider.Provider, modelItem)
	if err != nil {
		aitask.TryAutoDisableModel(ctx, modelItem, err)
		return aitask.WrapTaskError(err, task.TaskNo)
	}

	_, err = service.TryOn().CallbackTask(ctx, dto.TryOnTaskCallbackInput{
		TaskId:          int64(task.Id),
		Status:          consts.TryOnTaskStatusSucceeded,
		ResultImageName: result.ResultName,
		ResultImageUrl:  result.ResultURL,
		ResultSummary:   result.ResultSummary,
	})
	return aitask.WrapTaskError(err, task.TaskNo)
}

func loadTryOnTaskByNo(ctx context.Context, taskNo string) (*entity.AiTryOnTask, error) {
	cols := dao.AiTryOnTask.Columns()
	for i := 0; i < 3; i++ {
		var task entity.AiTryOnTask
		err := dao.AiTryOnTask.Ctx(ctx).
			Where(cols.TaskNo, taskNo).
			Limit(1).
			Scan(&task)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				if i < 2 {
					time.Sleep(300 * time.Millisecond)
					continue
				}
				return nil, nil
			}
			return nil, err
		}
		if task.Id != 0 {
			return &task, nil
		}
		if i < 2 {
			time.Sleep(300 * time.Millisecond)
		}
	}
	return nil, nil
}
