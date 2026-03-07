package tryon

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	amqp "github.com/rabbitmq/amqp091-go"

	"server/internal/model"
)

type rabbitMQConfig struct {
	Enabled     bool
	URL         string
	Queue       string
	ConsumerTag string
}

func getRabbitMQConfig(ctx context.Context) rabbitMQConfig {
	return rabbitMQConfig{
		Enabled:     g.Cfg().MustGet(ctx, "tryon.rabbitmq.enabled", true).Bool(),
		URL:         strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.rabbitmq.url", "amqp://guest:guest@127.0.0.1:5672/").String()),
		Queue:       strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.rabbitmq.queue", "tryon.generate").String()),
		ConsumerTag: strings.TrimSpace(g.Cfg().MustGet(ctx, "tryon.rabbitmq.consumerTag", "tryon-worker").String()),
	}
}

func publishGenerateMessage(ctx context.Context, message model.TryOnGenerateMessage) error {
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

	body, err := json.Marshal(message)
	if err != nil {
		return gerror.Wrap(err, "序列化试衣任务消息失败")
	}

	err = channel.PublishWithContext(ctx, "", config.Queue, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
	if err != nil {
		return gerror.Wrap(err, "发布试衣任务消息失败")
	}
	return nil
}