package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB

func ConnectDB() (err error) {
	dialector := sqlite.Open("Bibliotheca.db")

	connection, err := gorm.Open(dialector, &gorm.Config{})

	if err != nil {
		return err
	}

	if err := Migration(connection); err != nil {
		return err
	}

	db = connection

	return nil
}

func GetDB() *gorm.DB {
	return db
}
