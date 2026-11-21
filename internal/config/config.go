package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	Port         int
	DatabasePath string
	Secret       string
}

var config *Config

func LoadConfig() (err error) {
	// APP_PORT
	APP_PORT := os.Getenv("APP_PORT")
	if APP_PORT == "" {
		return errors.New("[Loading Env] APP_PORT is not set")
	}
	port, err := strconv.Atoi(APP_PORT)
	if err != nil {
		return errors.New("[Loading Env]" + err.Error())
	}
	if port <= 0 || port > 65535 {
		return errors.New("[Loading Env] APP_PORT should be between 0 and 65535")
	}

	// SECRET
	secret := os.Getenv("SECRET")
	if secret == "" {
		return errors.New("[Loading Env] SECRET is not set")
	}
	if len(secret) < 32 {
		return errors.New("[Loading Env] SECRET must be at least 32 bytes")
	}

	// DATABASE_PATH
	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		return errors.New("[Loading Env] DATABASE_PATH is not set")
	}

	config = &Config{
		Port:         port,
		DatabasePath: databasePath,
		Secret:       secret,
	}

	return nil

}

func GetConfig() *Config {
	return config
}
