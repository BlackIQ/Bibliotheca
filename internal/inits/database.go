package inits

import (
	"github.com/BlackIQ/Bibliotheca/internal/database"
)

func InitDB() (err error) {
	if err := database.ConnectDB(); err != nil {
		return err
	}

	return nil
}
