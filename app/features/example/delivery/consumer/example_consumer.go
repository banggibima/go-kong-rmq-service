package consumer

import (
	"context"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/banggibima/kong-rmq-service/app/domain/example_domain"
	"github.com/banggibima/kong-rmq-service/pkg/logger"
)

// StartExampleConsumer men-consume queue "example.created" dan memproses
// event secara async. Dijalankan sebagai goroutine terpisah dari HTTP server.
func StartExampleConsumer(ch *amqp.Channel, queueName string) {
	msgs, err := ch.Consume(
		queueName,
		"",    // consumer tag
		false, // auto-ack: false, kita ack manual biar aman kalau proses gagal
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,
	)
	if err != nil {
		logger.Error(context.Background(), "gagal mulai consume queue", err, map[string]interface{}{"queue": queueName})
		return
	}

	logger.Info(context.Background(), "consumer example.created siap jalan", map[string]interface{}{"queue": queueName})

	for msg := range msgs {
		var event example_domain.ExampleCreatedEvent
		if err := json.Unmarshal(msg.Body, &event); err != nil {
			logger.Error(context.Background(), "gagal unmarshal event, di-nack", err, nil)
			_ = msg.Nack(false, false) // buang ke dead-letter kalau ada, jangan requeue infinite loop
			continue
		}

		// TODO: proses event sesuai kebutuhan bisnis, misal kirim notifikasi,
		// update read-model, sinkron ke service lain, dll.
		logger.Info(context.Background(), "event example.created diterima", map[string]interface{}{
			"example_id": event.ID,
			"name":       event.Name,
		})

		_ = msg.Ack(false)
	}
}
