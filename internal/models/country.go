package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Country struct {
	ID        uuid.UUID      `gorm:"column:id; type:uuid; primaryKey"  json:"id"`
	Name      string         `gorm:"column:name; not null"             json:"name"`
	IsoCode   string         `gorm:"column:iso_name; not null"         json:"isoCode"`
	CreatedAt time.Time      `gorm:"column:created_at"                 json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at"                 json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at; index"          json:"-"`
}
