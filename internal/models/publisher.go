package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Publisher struct {
	ID        uuid.UUID      `gorm:"column:id; type:uuid; primaryKey"        json:"id"`
	Name      string         `gorm:"column:name; not null"                   json:"name"`
	CountryID uuid.UUID      `gorm:"column:country_id; type:uuid; not null"  json:"countryId"`
	Country   Country        `gorm:"foreignKey:CountryID"                    json:"-"`
	CreatedAt time.Time      `gorm:"column:created_at"                       json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at"                       json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at; index"                json:"-"`
}
