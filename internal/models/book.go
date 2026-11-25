package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Book struct {
	ID          uuid.UUID      `gorm:"column:id; type:uuid; primaryKey" json:"id"`
	Title       string         `gorm:"column:title" json:"title"`
	PublisherID uuid.UUID      `gorm:"column:publisher_id; type:uuid; not null" json:"publisherID"`
	Publisher   Publisher      `gorm:"foreignKey:PublisherID" json:"-"`
	Authors     []Author       `gorm:"many2many:book_authors" json:"-"`
	Translators []Translator   `gorm:"many2many:book_translators" json:"-"`
	CreatedAt   time.Time      `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt   time.Time      `gorm:"column:updated_at" json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at; index" json:"-"`
}
