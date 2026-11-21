package database

import (
	"gorm.io/gorm"

	"github.com/BlackIQ/Bibliotheca/internal/models"
)

func Migration(database *gorm.DB) (err error) {
	// Country
	if err := database.AutoMigrate(&models.Country{}); err != nil {
		return err
	}

	// Translator
	if err := database.AutoMigrate(&models.Translator{}); err != nil {
		return err
	}

	// Author
	if err := database.AutoMigrate(&models.Author{}); err != nil {
		return err
	}

	// Publisher
	if err := database.AutoMigrate(&models.Publisher{}); err != nil {
		return err
	}

	// Book
	if err := database.AutoMigrate(&models.Book{}); err != nil {
		return err
	}

	// BookAuthor
	// if err := database.AutoMigrate(&models.BookAuthor{}); err != nil {
	// 	return err
	// }

	// BookTranslator
	// if err := database.AutoMigrate(&models.BookTranslator{}); err != nil {
	// 	return err
	// }

	// BookPublisher
	// if err := database.AutoMigrate(&models.BookPublisher{}); err != nil {
	// 	return err
	// }

	return nil
}
