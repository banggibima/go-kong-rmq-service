package example_domain

import "context"

// ExampleUsecase adalah kontrak business logic yang dipakai oleh delivery/http layer.
type ExampleUsecase interface {
	Create(ctx context.Context, req CreateExampleRequest) (*Example, error)
	GetByID(ctx context.Context, id uint64) (*Example, error)
	List(ctx context.Context, limit, offset int) ([]Example, error)
	HandleExampleCreated(ctx context.Context, event ExampleCreatedEvent) error
}

// ExampleMySQLRepository adalah kontrak akses data MySQL yang dipakai oleh usecase layer.
type ExampleMySQLRepository interface {
	Insert(ctx context.Context, e *Example) error
	FindByID(ctx context.Context, id uint64) (*Example, error)
	FindAll(ctx context.Context, limit, offset int) ([]Example, error)
}

// ExampleCacheRepository adalah kontrak akses data Redis yang dipakai oleh usecase layer.
type ExampleCacheRepository interface {
	Get(ctx context.Context, id uint64) (*Example, error)
	Set(ctx context.Context, e *Example) error
	Invalidate(ctx context.Context, id uint64) error
}

// ExamplePublisher adalah kontrak publish event ke RabbitMQ yang dipakai oleh usecase layer.
type ExamplePublisher interface {
	PublishExampleCreated(ctx context.Context, event ExampleCreatedEvent) error
}
