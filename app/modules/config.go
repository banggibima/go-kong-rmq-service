package modules

import (
	"context"
	"time"

	"github.com/banggibima/kong-rmq-service/pkg/logger"
)

func contextTimeout() time.Duration {
	return 5 * time.Second
}

// InitInfra menginisialisasi semua koneksi infrastruktur (dipanggil setelah
// LoadConfig dan logger.Init supaya log config sudah dalam format JSON yang benar).
func InitInfra() error {
	if err := InitMySQL(); err != nil {
		return err
	}
	if err := InitRedis(); err != nil {
		return err
	}
	if err := InitRabbitMQ(); err != nil {
		return err
	}

	logger.Info(context.Background(), "semua koneksi infrastruktur berhasil diinisialisasi", nil)
	return nil
}

// ReconnectAll dipanggil otomatis oleh viper.OnConfigChange saat config berubah.
func ReconnectAll() {
	ctx := context.Background()

	if err := InitMySQL(); err != nil {
		logger.Error(ctx, "gagal reconnect mysql", err, nil)
	}
	if err := InitRedis(); err != nil {
		logger.Error(ctx, "gagal reconnect redis", err, nil)
	}
	if err := InitRabbitMQ(); err != nil {
		logger.Error(ctx, "gagal reconnect rabbitmq", err, nil)
	}
}
