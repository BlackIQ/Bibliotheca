package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Country struct {
	ID        uuid.UUID      `gorm:"column:id; type:uuid; primaryKey"`
	Name      string         `gorm:"column:name; not null"`
	IsoCode   string         `gorm:"column:iso_name; not null"`
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at; index"`
}
