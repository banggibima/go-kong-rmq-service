package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/spf13/viper"

	"github.com/banggibima/kong-rmq-service/app/features/example/delivery/consumer"
	http_delivery "github.com/banggibima/kong-rmq-service/app/features/example/delivery/http"
	mysql_repo "github.com/banggibima/kong-rmq-service/app/features/example/repository/mysql"
	rabbitmq_repo "github.com/banggibima/kong-rmq-service/app/features/example/repository/rabbitmq"
	redis_repo "github.com/banggibima/kong-rmq-service/app/features/example/repository/redis"
	"github.com/banggibima/kong-rmq-service/app/features/example/usecase"
	"github.com/banggibima/kong-rmq-service/app/domain/example_domain"
	"github.com/banggibima/kong-rmq-service/app/modules"
	"github.com/banggibima/kong-rmq-service/pkg/logger"
)

func main() {
	ctx := context.Background()

	// 1. Load config, siapkan logger, baru init semua koneksi infrastruktur
	cfgPath := os.Getenv("CONFIG_PATH")
	if cfgPath == "" {
		cfgPath = "config/env.json"
	}
	modules.LoadConfig(cfgPath)
	logger.Init(viper.GetString("app.log_level"))

	if err := modules.InitInfra(); err != nil {
		panic(err)
	}

	// 2. Auto-migrate schema (untuk demo; di production biasanya pakai migration tool terpisah)
	if err := modules.DB.AutoMigrate(&example_domain.Example{}); err != nil {
		logger.Error(ctx, "gagal migrasi schema", err, nil)
	}

	// 3. Wiring dependency: repository -> usecase -> handler
	mysqlRepo := mysql_repo.NewExampleMySQLRepository(modules.DB)
	cacheRepo := redis_repo.NewExampleCacheRepository(modules.Rds)
	publisher := rabbitmq_repo.NewExamplePublisher(
		modules.RmqCh,
		viper.GetString("rabbitmq.exchange"),
		viper.GetString("rabbitmq.routing_key"),
	)

	exampleUsecase := usecase.NewExampleUsecase(mysqlRepo, cacheRepo, publisher)
	exampleHandler := http_delivery.NewExampleHandler(exampleUsecase)

	// 4. Jalankan consumer RabbitMQ di goroutine terpisah
	go consumer.StartExampleConsumer(modules.RmqCh, viper.GetString("rabbitmq.queue"))

	// 5. Setup router & routes
	router := mux.NewRouter()
	http_delivery.RegisterHealthRoute(router)
	exampleHandler.RegisterRoutes(router)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", viper.GetInt("app.port")),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		logger.Info(ctx, "service berjalan", map[string]interface{}{"port": viper.GetInt("app.port")})
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error(ctx, "server error", err, nil)
			os.Exit(1)
		}
	}()

	// 6. Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info(ctx, "shutting down service...", nil)

	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)

	if modules.RmqCh != nil {
		_ = modules.RmqCh.Close()
	}
	if modules.RmqConn != nil {
		_ = modules.RmqConn.Close()
	}

	logger.Info(ctx, "service berhenti dengan bersih", nil)
}
