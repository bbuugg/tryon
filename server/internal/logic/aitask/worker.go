package aitask

import (
	"context"
	"encoding/json"
	"server/internal/model/entity"
	"server/internal/service"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	amqp "github.com/rabbitmq/amqp091-go"
)

// TaskHandler is a function that processes an AI task.
type TaskHandler func(ctx context.Context, taskNo string) error

var (
	startWorkerOnce sync.Once
	taskHandlers    = make(map[string]TaskHandler)
)

// RegisterTaskHandler registers a handler for a specific task type.
func RegisterTaskHandler(taskType string, handler TaskHandler) {
	taskHandlers[taskType] = handler
}

// StartWorker starts the background task consumer.
func StartWorker(ctx context.Context) {
	startWorkerOnce.Do(func() {
		config := getRabbitMQConfig(ctx)
		if !config.Enabled {
			g.Log().Info(ctx, "AI Task RabbitMQ worker disabled")
			return
		}
		go consumeTaskQueue(context.Background())
	})
}

func consumeTaskQueue(ctx context.Context) {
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

	g.Log().Infof(ctx, "AI task worker started, queue=%s", config.Queue)
	for delivery := range deliveries {
		handleTaskDelivery(ctx, delivery)
	}
	return gerror.New("RabbitMQ 消费通道已关闭")
}

func handleTaskDelivery(ctx context.Context, delivery amqp.Delivery) {
	var message AiTaskMessage
	if err := json.Unmarshal(delivery.Body, &message); err != nil {
		g.Log().Error(ctx, err)
		_ = delivery.Ack(false)
		return
	}

	if err := processAiTask(ctx, message.TaskNo); err != nil {
		g.Log().Errorf(ctx, "Task %s failed: %v", message.TaskNo, err)
	}

	_ = delivery.Ack(false)
}

func processAiTask(ctx context.Context, taskNo string) error {
	if taskNo == "" {
		return gerror.New("TaskNo 不能为空")
	}

	var taskRecord *entity.AiTask
	var err error

	// Retry once if not found, to handle DB transaction race condition
	for i := 0; i < 3; i++ {
		taskRecord, err = service.AiTask().GetTask(ctx, taskNo)
		if err == nil && taskRecord != nil {
			break
		}
		if i < 2 {
			time.Sleep(500 * time.Millisecond)
		}
	}

	if err != nil {
		return err
	}

	if taskRecord != nil {
		handler := taskHandlers[taskRecord.TaskType]
		if handler != nil {
			return handler(ctx, taskNo)
		}
	}

	// Fallback: If not in ai_task table, or no specific handler found for its type,
	// try all registered handlers. This maintains backward compatibility for
	// specific task tables like ai_try_on_task.
	for _, handler := range taskHandlers {
		err := handler(ctx, taskNo)
		if err == nil {
			return nil
		}
	}

	return gerror.Newf("No handler could process task: %s", taskNo)
}
