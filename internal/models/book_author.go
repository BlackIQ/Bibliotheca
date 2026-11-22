package models

import (
	"github.com/google/uuid"
)

type BookAuthor struct {
	BookID   uuid.UUID `gorm:"type:uuid; primaryKey"  json:"bookId"`
	AuthorID uuid.UUID `gorm:"type:uuid; primaryKey"  json:"authorId"`
}
