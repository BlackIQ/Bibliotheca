package inits

import (
	"github.com/BlackIQ/Bibliotheca/internal/config"
	"github.com/joho/godotenv"
)

func InitDotenv() (err error) {
	if err := godotenv.Load(".env"); err != nil {
		return err
	}

	if err := config.LoadConfig(); err != nil {
		return err
	}

	return nil
}
