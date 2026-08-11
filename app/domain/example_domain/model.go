package example_domain

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("data tidak ditemukan")

// Example adalah entity utama fitur contoh ini.
type Example struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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
