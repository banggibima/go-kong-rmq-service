package usecase

import (
	"context"

	"github.com/banggibima/kong-rmq-service/app/domain/example_domain"
	"github.com/banggibima/kong-rmq-service/pkg/logger"
)

type exampleUsecase struct {
	mysqlRepo example_domain.ExampleMySQLRepository
	cacheRepo example_domain.ExampleCacheRepository
	publisher example_domain.ExamplePublisher
}

// NewExampleUsecase meng-construct implementasi ExampleUsecase.
// Usecase cuma tahu interface (domain), bukan implementasi konkret repository,
// supaya gampang di-mock waktu unit test.
func NewExampleUsecase(
	mysqlRepo example_domain.ExampleMySQLRepository,
	cacheRepo example_domain.ExampleCacheRepository,
	publisher example_domain.ExamplePublisher,
) example_domain.ExampleUsecase {
	return &exampleUsecase{
		mysqlRepo: mysqlRepo,
		cacheRepo: cacheRepo,
		publisher: publisher,
	}
}

func (u *exampleUsecase) Create(ctx context.Context, req example_domain.CreateExampleRequest) (*example_domain.Example, error) {
	entity := &example_domain.Example{
		Name:   req.Name,
		Status: "ACTIVE",
	}

	if err := u.mysqlRepo.Insert(ctx, entity); err != nil {
		logger.Error(ctx, "gagal insert example ke mysql", err, nil)
		return nil, err
	}

	// Publish event ke RabbitMQ secara async (goroutine) supaya request utama
	// tidak menunggu proses downstream — mirip pola kirim trx log di micro-template.
	go func(e example_domain.Example) {
		bgCtx := context.Background()
		event := example_domain.ExampleCreatedEvent{
			ID:        e.ID,
			Name:      e.Name,
			CreatedAt: e.CreatedAt,
		}
		if err := u.publisher.PublishExampleCreated(bgCtx, event); err != nil {
			logger.Error(bgCtx, "gagal publish event example.created", err, map[string]interface{}{
				"example_id": e.ID,
			})
		}
	}(*entity)

	return entity, nil
}

func (u *exampleUsecase) GetByID(ctx context.Context, id uint64) (*example_domain.Example, error) {
	// Cache-aside pattern: cek Redis dulu, kalau miss baru ke MySQL.
	cached, err := u.cacheRepo.Get(ctx, id)
	if err != nil {
		logger.Warn(ctx, "gagal baca cache, fallback ke mysql", map[string]interface{}{"error": err.Error()})
	}
	if cached != nil {
		return cached, nil
	}

	entity, err := u.mysqlRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if entity == nil {
		return nil, example_domain.ErrNotFound
	}

	if err := u.cacheRepo.Set(ctx, entity); err != nil {
		logger.Warn(ctx, "gagal set cache", map[string]interface{}{"error": err.Error()})
	}

	return entity, nil
}

func (u *exampleUsecase) List(ctx context.Context, limit, offset int) ([]example_domain.Example, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return u.mysqlRepo.FindAll(ctx, limit, offset)
}

// HandleExampleCreated memproses event "example.created" dari RabbitMQ.
// Dipanggil oleh delivery/consumer setelah pesan berhasil di-unmarshal.
func (u *exampleUsecase) HandleExampleCreated(ctx context.Context, event example_domain.ExampleCreatedEvent) error {
	// TODO: proses event sesuai kebutuhan bisnis, misal kirim notifikasi,
	// update read-model, sinkron ke service lain, dll.
	logger.Info(ctx, "event example.created diterima", map[string]interface{}{
		"example_id": event.ID,
		"name":       event.Name,
	})
	return nil
}
