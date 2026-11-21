package main

import (
	"log"

	"github.com/BlackIQ/Bibliotheca/internal/inits"
	"github.com/BlackIQ/Bibliotheca/internal/router"
)

func init() {
	if err := inits.Initialize(); err != nil {
		log.Fatalf("[main.go] Entry init : %v\n", err.Error())
	}
}

func main() {
	router := router.SetupRouter()

	if err := router.Run("0.0.0.0:8080"); err != nil {
		log.Fatalf("Error running the app: %v\n", err.Error())
	}
}
