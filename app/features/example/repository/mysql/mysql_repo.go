package mysql_repo

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"github.com/banggibima/kong-rmq-service/app/domain/example_domain"
)

type exampleMySQLRepo struct {
	db *gorm.DB
}

// NewExampleMySQLRepository meng-construct implementasi ExampleMySQLRepository.
func NewExampleMySQLRepository(db *gorm.DB) example_domain.ExampleMySQLRepository {
	return &exampleMySQLRepo{db: db}
}

func (r *exampleMySQLRepo) Insert(ctx context.Context, e *example_domain.Example) error {
	return r.db.WithContext(ctx).Create(e).Error
}

func (r *exampleMySQLRepo) FindByID(ctx context.Context, id uint64) (*example_domain.Example, error) {
	var e example_domain.Example
	err := r.db.WithContext(ctx).First(&e, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *exampleMySQLRepo) FindAll(ctx context.Context, limit, offset int) ([]example_domain.Example, error) {
	var list []example_domain.Example
	err := r.db.WithContext(ctx).
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, err
}
