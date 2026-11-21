package inits

import (
	"errors"

	"github.com/joho/godotenv"

	"github.com/BlackIQ/Bibliotheca/internal/config"
)

func InitDotenv() (err error) {
	if err := godotenv.Load(".env"); err != nil {
		return errors.New("[dotenv.go] Load .env:" + err.Error())
	}

	if err := config.LoadConfig(); err != nil {
		return errors.New("[dotenv.go] Load config:" + err.Error())
	}

	return nil
}
