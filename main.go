package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/BlackIQ/Bibliotheca/internal/config"
	"github.com/BlackIQ/Bibliotheca/internal/database"
	"github.com/BlackIQ/Bibliotheca/internal/inits"
	"github.com/BlackIQ/Bibliotheca/internal/router"
)

func init() {
	if err := inits.Initialize(); err != nil {
		log.Fatalf("[main.go] Entry init : %v\n", err.Error())
	}
}

func main() {
	cfg := config.GetConfig()

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	db := database.GetDB()

	router := router.SetupRouter(db)

	if err := router.Run("0.0.0.0:8080"); err != nil {
		log.Fatalf("Error running the app: %v\n", err.Error())
	}
}
