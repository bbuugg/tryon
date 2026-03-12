package aitask

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	amqp "github.com/rabbitmq/amqp091-go"
)

type rabbitMQConfig struct {
	Enabled     bool
	URL         string
	Queue       string
	ConsumerTag string
}

func getRabbitMQConfig(ctx context.Context) rabbitMQConfig {
	return rabbitMQConfig{
		Enabled:     g.Cfg().MustGet(ctx, "rabbitmq.enabled", true).Bool(),
		URL:         strings.TrimSpace(g.Cfg().MustGet(ctx, "rabbitmq.url", "amqp://guest:guest@127.0.0.1:5672/").String()),
		Queue:       strings.TrimSpace(g.Cfg().MustGet(ctx, "rabbitmq.queue", "aitask.generic").String()),
		ConsumerTag: strings.TrimSpace(g.Cfg().MustGet(ctx, "rabbitmq.consumerTag", "aitask-worker").String()),
	}
}

// AiTaskMessage is the message payload for AI tasks.
type AiTaskMessage struct {
	TaskNo string `json:"taskNo"`
}

// PublishTask publishes an AI task to the message queue.
func PublishTask(ctx context.Context, taskNo string) error {
	config := getRabbitMQConfig(ctx)
	if !config.Enabled {
		return gerror.New("RabbitMQ 未启用")
	}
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

	message := AiTaskMessage{
		TaskNo: taskNo,
	}

	body, err := json.Marshal(message)
	if err != nil {
		return gerror.Wrap(err, "序列化AI任务消息失败")
	}

	err = channel.PublishWithContext(ctx, "", config.Queue, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
	if err != nil {
		return gerror.Wrap(err, "发布AI任务消息失败")
	}
	return nil
}
