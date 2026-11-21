package router

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.Use(cors.Default())

	// Base path: /
	router.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })       // GET - /
	router.GET("/health", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // GET - /health
	router.GET("/ping", func(ctx *gin.Context) { ctx.String(http.StatusOK, "pong") })  // GET - /ping

	// Base path: /api
	apiGroup := router.Group("/api")

	// Base path: /api/books
	bookGroup := apiGroup.Group("/books")
	bookGroup.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // GET - /api/books

	// Base path: /api/authors
	authorGroup := apiGroup.Group("/authors")
	authorGroup.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // GET - /api/authors

	// Base path: /api/translators
	translatorGroup := apiGroup.Group("/translators")
	translatorGroup.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // GET - /api/translators

	// Base path: /api/publishers
	publisherGroup := apiGroup.Group("/publishers")
	publisherGroup.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // GET - /api/publishers

	// Base path: /api/countries
	countryGroup := apiGroup.Group("/countries")
	countryGroup.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // GET - /api/countries

	return router
}
