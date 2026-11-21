package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Translator struct {
	ID        uuid.UUID      `gorm:"column:id; type:uuid; primaryKey"  json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at"                 json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"                 json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at; index"          json:"-"`
}
