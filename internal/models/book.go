package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Book struct {
	ID          uuid.UUID      `gorm:"column:id; type:uuid; primaryKey"`
	Title       string         `gorm:"column:title"`
	PublisherID uuid.UUID      `gorm:"column:publisher_id; type:uuid; not null"`
	Publisher   Publisher      `gorm:"foreignKey:PublisherID"`
	Authors     []Author       `gorm:"many2many:book_authors"`
	Translators []Translator   `gorm:"many2many:book_translators"`
	CreatedAt   time.Time      `gorm:"column:created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at; index"`
}
