package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID      `gorm:"column:id; type:uuid; primaryKey"`
	Name         string         `gorm:"column:name; not null"`
	Email        string         `gorm:"column:email; not null"`
	PasswordHash string         `gorm:"column:password_hash; not null"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at; index"`
}
