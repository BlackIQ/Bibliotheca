package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Translator struct {
	ID        uuid.UUID      `gorm:"column:id; type:uuid; primaryKey"        json:"id"`
	FirstName string         `gorm:"column:first_name; not null"             json:"firstName"`
	LastName  string         `gorm:"column:last_name; not null"              json:"lastName"`
	CountryID uuid.UUID      `gorm:"column:country_id; type:uuid; not null"  json:"countryId"`
	Country   Country        `gorm:"foreignKey:CountryID"                    json:"-"`
	CreatedAt time.Time      `gorm:"column:created_at"                       json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at"                       json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at; index"                json:"-"`
}
