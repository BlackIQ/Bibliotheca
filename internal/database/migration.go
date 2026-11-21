package database

import (
	"errors"

	"gorm.io/gorm"

	"github.com/BlackIQ/Bibliotheca/internal/models"
)

func Migration(database *gorm.DB) (err error) {
	// Country
	if err := database.AutoMigrate(&models.Country{}); err != nil {
		return errors.New("[migration.py] Cannot migrate Country:" + err.Error())
	}

	// Translator
	if err := database.AutoMigrate(&models.Translator{}); err != nil {
		return errors.New("[migration.py] Cannot migrate Translator:" + err.Error())
	}

	// Author
	if err := database.AutoMigrate(&models.Author{}); err != nil {
		return errors.New("[migration.py] Cannot migrate Author:" + err.Error())
	}

	// Publisher
	if err := database.AutoMigrate(&models.Publisher{}); err != nil {
		return errors.New("[migration.py] Cannot migrate Publisher:" + err.Error())
	}

	// Book
	if err := database.AutoMigrate(&models.Book{}); err != nil {
		return errors.New("[migration.py] Cannot migrate Book:" + err.Error())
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
