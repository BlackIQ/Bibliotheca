package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Translator struct {
	ID        uuid.UUID      `gorm:"column:id; type:uuid; primaryKey"`
	FirstName string         `gorm:"column:first_name; not null"`
	LastName  string         `gorm:"column:last_name; not null"`
	CountryID uuid.UUID      `gorm:"column:country_id; type:uuid; not null"`
	Country   Country        `gorm:"foreignKey:CountryID"`
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at; index"`
}
