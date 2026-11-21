package database

import (
	"errors"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/BlackIQ/Bibliotheca/internal/config"
)

var db *gorm.DB

func ConnectDB() (err error) {
	cfg := config.GetConfig()

	dialector := sqlite.Open(cfg.DatabasePath)

	connection, err := gorm.Open(dialector, &gorm.Config{})

	if err != nil {
		return errors.New("[database.py] DB Connection:" + err.Error())
	}

	if err := Migration(connection); err != nil {
		return errors.New("[database.py] DB Migration:" + err.Error())
	}

	db = connection

	return nil
}

func GetDB() *gorm.DB {
	return db
}
