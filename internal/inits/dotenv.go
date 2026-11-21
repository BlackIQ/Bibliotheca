package inits

import (
	"github.com/joho/godotenv"
)

func InitDotenv() (err error) {
	if err := godotenv.Load(".env"); err != nil {
		return err
	}

	return nil
}
