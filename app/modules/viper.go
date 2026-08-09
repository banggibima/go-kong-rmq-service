package modules

import (
	"context"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
	"github.com/banggibima/kong-rmq-service/pkg/logger"
)

// LoadConfig membaca config/env.json dan mengaktifkan hot-reload:
// kalau file config berubah, koneksi (MySQL/Redis/RabbitMQ) di-reconnect
// otomatis tanpa perlu restart service.
func LoadConfig(path string) {
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		panic("gagal membaca config: " + err.Error())
	}

	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		logger.Info(context.Background(), "config berubah, reconnect semua koneksi", map[string]interface{}{
			"file": e.Name,
		})
		ReconnectAll()
	})
}
