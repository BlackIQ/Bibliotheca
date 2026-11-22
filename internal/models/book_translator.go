package models

import (
	"github.com/google/uuid"
)

type BookTranslator struct {
	BookID       uuid.UUID `gorm:"type:uuid; primaryKey"`
	TranslatorID uuid.UUID `gorm:"type:uuid; primaryKey"`
}
