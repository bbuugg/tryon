package tryon

import (
	"context"
	"encoding/json"
	"fmt"
	"server/internal/dto"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	amqp "github.com/rabbitmq/amqp091-go"

	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/aitask"
	"server/internal/model/entity"
	"server/internal/service"
)

var startWorkerOnce sync.Once

func StartWorker(ctx context.Context) {
	startWorkerOnce.Do(func() {
		config := getRabbitMQConfig(ctx)
		if !config.Enabled {
			g.Log().Info(ctx, "try-on RabbitMQ worker disabled")
			return
		}
		go consumeGenerateQueue(context.Background())
	})
}

func consumeGenerateQueue(ctx context.Context) {
	for {
		err := runConsumeSession(ctx)
		if err != nil {
			g.Log().Error(ctx, err)
			time.Sleep(5 * time.Second)
			continue
		}
		return
	}
}

func runConsumeSession(ctx context.Context) error {
	config := getRabbitMQConfig(ctx)
	if config.URL == "" || config.Queue == "" {
		return gerror.New("RabbitMQ 配置不完整")
	}

	conn, err := amqp.Dial(config.URL)
	if err != nil {
		return gerror.Wrap(err, "连接RabbitMQ失败")
	}
	defer conn.Close()

	channel, err := conn.Channel()
	if err != nil {
		return gerror.Wrap(err, "创建RabbitMQ通道失败")
	}
	defer channel.Close()

	_, err = channel.QueueDeclare(config.Queue, true, false, false, false, nil)
	if err != nil {
		return gerror.Wrap(err, "声明RabbitMQ队列失败")
	}

	deliveries, err := channel.Consume(config.Queue, config.ConsumerTag, false, false, false, false, nil)
	if err != nil {
		return gerror.Wrap(err, "启动RabbitMQ消费者失败")
	}

	g.Log().Infof(ctx, "try-on worker started, queue=%s", config.Queue)
	for delivery := range deliveries {
		handleGenerateDelivery(ctx, delivery)
	}
	return gerror.New("RabbitMQ 消费通道已关闭")
}

func handleGenerateDelivery(ctx context.Context, delivery amqp.Delivery) {
	var message dto.TryOnGenerateMessage
	if err := json.Unmarshal(delivery.Body, &message); err != nil {
		g.Log().Error(ctx, err)
		_ = delivery.Ack(false)
		return
	}

	if err := processGenerateMessage(ctx, message); err != nil {
		logTryOnWorkerFailure(ctx, message.TaskId, err)
		if message.TaskId > 0 {
			_, _ = service.TryOn().CallbackTask(ctx, dto.TryOnTaskCallbackInput{
				TaskId:     message.TaskId,
				Status:     consts.TryOnTaskStatusFailed,
				FailReason: resolveTryOnFailReason(err),
			})
		}
	}

	_ = delivery.Ack(false)
}

func processGenerateMessage(ctx context.Context, message dto.TryOnGenerateMessage) error {
	if message.TaskId <= 0 {
		return gerror.New("任务ID不能为空")
	}

	var task entity.AiTryOnTask
	err := dao.AiTryOnTask.Ctx(ctx).
		Where(dao.AiTryOnTask.Columns().Id, message.TaskId).
		Limit(1).
		Scan(&task)
	if err != nil {
		return err
	}
	if task.Id == 0 {
		return gerror.New("试衣任务不存在")
	}
	if task.Status == consts.TryOnTaskStatusSucceeded || task.Status == consts.TryOnTaskStatusFailed {
		return nil
	}
	provider, modelItem, err := resolveProviderModel(ctx, task.ProviderKey, task.ModelKey)
	if err != nil {
		return aitask.WrapTaskError(err, task.TaskNo)
	}

	_, err = service.TryOn().CallbackTask(ctx, dto.TryOnTaskCallbackInput{
		TaskId:        message.TaskId,
		Status:        consts.TryOnTaskStatusProcessing,
		ResultSummary: fmt.Sprintf("已接单，正在调用 %s/%s 执行试衣生成流程...", provider.Provider.ProviderKey, modelItem.ModelKey),
	})
	if err != nil {
		return aitask.WrapTaskError(err, task.TaskNo)
	}

	// Build the prompt using the try-on prompt builder
	prompt := buildTryOnPrompt(&task)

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
		TaskId:          message.TaskId,
		Status:          consts.TryOnTaskStatusSucceeded,
		ResultImageName: result.ResultName,
		ResultImageUrl:  result.ResultURL,
		ResultSummary:   result.ResultSummary,
	})
	return aitask.WrapTaskError(err, task.TaskNo)
}

func logTryOnWorkerFailure(ctx context.Context, taskId int64, err error) {
	taskNo := aitask.GetTaskNo(err)
	var userErr *aitask.UserFacingError
	if gerror.As(err, &userErr) {
		g.Log().Errorf(ctx, "try-on task failed, taskId=%d, taskNo=%s, code=%s, requestId=%s, userMessage=%s, err=%v", taskId, taskNo, userErr.Code, userErr.RequestID, userErr.UserMessage, userErr.Cause)
		return
	}
	g.Log().Errorf(ctx, "try-on task failed, taskId=%d, taskNo=%s, err=%v", taskId, taskNo, err)
}
