package main

import (
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.Use(cors.Default())

	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(
			http.StatusOK,
			gin.H{
				"message": "Welcone!",
			},
		)
	})

	if err := router.Run("0.0.0.0:8080"); err != nil {
		log.Fatalf("Error running the app: %v\n", err.Error())
	}
}
