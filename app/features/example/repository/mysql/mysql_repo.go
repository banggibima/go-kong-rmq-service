package mysql_repo

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"github.com/banggibima/kong-rmq-service/app/domain/example_domain"
)

// ExampleModel adalah representasi tabel di database. Entity domain (Example)
// sengaja dipisahkan dari detail persistence (GORM) supaya domain tetap murni.
type ExampleModel struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement"`
	Name      string    `gorm:"column:name;type:varchar(100);not null"`
	Status    string    `gorm:"column:status;type:varchar(20);not null;default:ACTIVE"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (ExampleModel) TableName() string {
	return "examples"
}

func toModel(e example_domain.Example) ExampleModel {
	return ExampleModel{
		ID:        e.ID,
		Name:      e.Name,
		Status:    e.Status,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func fromModel(m ExampleModel) example_domain.Example {
	return example_domain.Example{
		ID:        m.ID,
		Name:      m.Name,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

type exampleMySQLRepo struct {
	db *gorm.DB
}

// NewExampleMySQLRepository meng-construct implementasi ExampleMySQLRepository.
func NewExampleMySQLRepository(db *gorm.DB) example_domain.ExampleMySQLRepository {
	return &exampleMySQLRepo{db: db}
}

func (r *exampleMySQLRepo) Insert(ctx context.Context, e *example_domain.Example) error {
	m := toModel(*e)
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	*e = fromModel(m)
	return nil
}

func (r *exampleMySQLRepo) FindByID(ctx context.Context, id uint64) (*example_domain.Example, error) {
	var m ExampleModel
	err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	e := fromModel(m)
	return &e, nil
}

func (r *exampleMySQLRepo) FindAll(ctx context.Context, limit, offset int) ([]example_domain.Example, error) {
	var models []ExampleModel
	err := r.db.WithContext(ctx).
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	list := make([]example_domain.Example, 0, len(models))
	for _, m := range models {
		list = append(list, fromModel(m))
	}
	return list, nil
}
