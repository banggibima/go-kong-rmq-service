package example_domain

import "time"

// Example adalah entity utama fitur contoh ini.
// Tabel: examples
type Example struct {
	ID        uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"column:name;type:varchar(100);not null"`
	Status    string    `json:"status" gorm:"column:status;type:varchar(20);not null;default:ACTIVE"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (Example) TableName() string {
	return "examples"
}

// CreateExampleRequest adalah payload untuk POST /example
type CreateExampleRequest struct {
	Name string `json:"name" validate:"required"`
}

// ExampleCreatedEvent adalah payload yang dipublish ke RabbitMQ
// setiap kali sebuah Example berhasil dibuat, supaya service lain
// bisa react secara async (event-driven).
type ExampleCreatedEvent struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
