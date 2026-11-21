package inits

import (
	"errors"

	"github.com/BlackIQ/Bibliotheca/internal/database"
)

func InitDB() (err error) {
	if err := database.ConnectDB(); err != nil {
		return errors.New("[database.go] Connect database: " + err.Error())
	}

	return nil
}
