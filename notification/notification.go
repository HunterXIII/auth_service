package notification

import (
	"context"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Notification struct {
	UserId  int64  `json:"user_id"`
	Email   string `json:"email"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type NotificationProducer struct {
	channel *amqp.Channel
}

// NewNotificationProducer создает продюсера и один раз объявляет очередь
func NewNotificationProducer(conn *amqp.Connection) (*NotificationProducer, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	// Декларируем очередь один раз при инициализации
	_, err = ch.QueueDeclare(
		"notification",
		true, // durable
		false,
		false,
		false,
		amqp.Table{amqp.QueueTypeArg: amqp.QueueTypeQuorum},
	)
	if err != nil {
		return nil, err
	}

	return &NotificationProducer{channel: ch}, nil
}

func (p *NotificationProducer) Publish(ctx context.Context, n Notification) error {
	msg, err := json.Marshal(n)
	if err != nil {
		return err
	}

	return p.channel.PublishWithContext(ctx,
		"",             // exchange
		"notification", // routing key (имя очереди)
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent, // Гарантирует сохранение сообщения на диске
			ContentType:  "application/json",
			Body:         msg,
		})
}
