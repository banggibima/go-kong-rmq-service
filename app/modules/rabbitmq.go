package modules

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/spf13/viper"
)

var (
	RmqConn *amqp.Connection
	RmqCh   *amqp.Channel
)

// InitRabbitMQ membuka koneksi + channel ke RabbitMQ, lalu memastikan
// exchange dan queue yang dibutuhkan sudah declared dan ter-bind.
func InitRabbitMQ() error {
	conn, err := amqp.Dial(viper.GetString("rabbitmq.url"))
	if err != nil {
		return fmt.Errorf("gagal konek rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("gagal buka channel rabbitmq: %w", err)
	}

	if err := ch.Qos(viper.GetInt("rabbitmq.prefetch_count"), 0, false); err != nil {
		return fmt.Errorf("gagal set qos rabbitmq: %w", err)
	}

	exchange := viper.GetString("rabbitmq.exchange")
	exchangeType := viper.GetString("rabbitmq.exchange_type")
	queue := viper.GetString("rabbitmq.queue")
	routingKey := viper.GetString("rabbitmq.routing_key")

	if err := ch.ExchangeDeclare(exchange, exchangeType, true, false, false, false, nil); err != nil {
		return fmt.Errorf("gagal declare exchange: %w", err)
	}

	q, err := ch.QueueDeclare(queue, true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("gagal declare queue: %w", err)
	}

	if err := ch.QueueBind(q.Name, routingKey, exchange, false, nil); err != nil {
		return fmt.Errorf("gagal bind queue: %w", err)
	}

	RmqConn = conn
	RmqCh = ch
	return nil
}
