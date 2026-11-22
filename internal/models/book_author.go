package models

import (
	"github.com/google/uuid"
)

type BookAuthor struct {
	BookID   uuid.UUID `gorm:"type:uuid; primaryKey"`
	AuthorID uuid.UUID `gorm:"type:uuid; primaryKey"`
}
