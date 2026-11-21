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
	Environment  string
}

var config *Config

func LoadConfig() (err error) {
	// APP_ENV
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "development"
	}
	if environment != "development" && environment != "production" {
		return errors.New("[config.py] Invalid APP_ENV")
	}

	// APP_PORT
	APP_PORT := os.Getenv("APP_PORT")
	if APP_PORT == "" {
		return errors.New("[config.py] Read Port: APP_PORT is not set")
	}
	port, err := strconv.Atoi(APP_PORT)
	if err != nil {
		return errors.New("[config.py] Port conversion:" + err.Error())
	}
	if port <= 0 || port > 65535 {
		return errors.New("[config.py] Validation Port: Port should be between 0 and 65535")
	}

	// SECRET
	secret := os.Getenv("SECRET")
	if secret == "" {
		return errors.New("[config.py] Read Secret: SECRET is not set")
	}
	if len(secret) < 32 {
		return errors.New("[config.py] Validation Secret: Secret must be at least 32 bytes")
	}

	// DATABASE_PATH
	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		return errors.New("[config.py] Read DB path: DATABASE_PATH is not set")
	}

	config = &Config{
		Port:         port,
		DatabasePath: databasePath,
		Secret:       secret,
		Environment:  environment,
	}

	return nil
}

func GetConfig() *Config {
	return config
}
