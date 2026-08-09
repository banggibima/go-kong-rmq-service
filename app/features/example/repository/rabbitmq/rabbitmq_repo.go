package rabbitmq_repo

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/banggibima/kong-rmq-service/app/domain/example_domain"
)

type examplePublisher struct {
	ch           *amqp.Channel
	exchange     string
	routingKey   string
}

// NewExamplePublisher meng-construct implementasi ExamplePublisher.
// ch, exchange, routingKey diambil dari modules.RmqCh & config/env.json.
func NewExamplePublisher(ch *amqp.Channel, exchange, routingKey string) example_domain.ExamplePublisher {
	return &examplePublisher{ch: ch, exchange: exchange, routingKey: routingKey}
}

// PublishExampleCreated mempublish event secara async ke RabbitMQ,
// supaya consumer/service lain bisa react tanpa membuat request utama menunggu.
func (p *examplePublisher) PublishExampleCreated(ctx context.Context, event example_domain.ExampleCreatedEvent) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("gagal marshal event: %w", err)
	}

	return p.ch.PublishWithContext(
		ctx,
		p.exchange,
		p.routingKey,
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)
}
