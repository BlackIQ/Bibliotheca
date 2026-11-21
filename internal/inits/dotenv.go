package inits

import (
	"errors"
	"os"

	"github.com/joho/godotenv"

	"github.com/BlackIQ/Bibliotheca/internal/config"
)

func InitDotenv() (err error) {
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return errors.New("[dotenv.go] Load Env: " + err.Error())
		}
	}

	if err := config.LoadConfig(); err != nil {
		return errors.New("[dotenv.go] Load config: " + err.Error())
	}

	return nil
}
