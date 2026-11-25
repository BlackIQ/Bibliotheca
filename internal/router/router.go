package router

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/BlackIQ/Bibliotheca/internal/handler"
	"github.com/BlackIQ/Bibliotheca/internal/middlewares"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.Use(cors.Default())

	// Root //
	router.GET("/", func(ctx *gin.Context) { ctx.JSON(http.StatusOK, gin.H{"a": "b"}) }) // GET  /
	router.GET("/health", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })   // GET  /health
	router.GET("/ping", func(ctx *gin.Context) { ctx.String(http.StatusOK, "pong") })    // GET  /ping

	// API //
	apiGroup := router.Group("/api") // Base path  /api

	// Auth //
	authGroup := apiGroup.Group("/auth")      // Base path  /api/auth
	authGroup.POST("/signup", handler.Signup) // POST       /api/auth/signup
	authGroup.POST("/signin", handler.Signin) // POST       /api/auth/signin

	// User //
	userGroup := apiGroup.Group("/users") // Base path  /api/users
	userGroup.Use(middlewares.AuthMiddleware())
	userGroup.GET("/me", handler.Me) // GET        /api/users/me

	// API-Books //
	bookGroup := apiGroup.Group("/books") // Base path: /api/books
	bookGroup.Use(middlewares.AuthMiddleware())
	bookGroup.GET("", handler.ListBooks)         // GET        /api/books
	bookGroup.GET("/:id", handler.OneBook)       // GET        /api/books/:id
	bookGroup.POST("", handler.CreateBook)       // POST       /api/books
	bookGroup.PATCH("/:id", handler.UpdateBook)  // PATCH      /api/books/:id
	bookGroup.DELETE("/:id", handler.DeleteBook) // DELETE     /api/books/:id

	//  API-Authors //
	authorGroup := apiGroup.Group("/authors") // Base path  /api/authors
	authorGroup.Use(middlewares.AuthMiddleware())
	authorGroup.GET("", handler.ListAuthers)         // GET        /api/authors
	authorGroup.GET("/:id", handler.OneAuther)       // GET        /api/authors/:id
	authorGroup.POST("", handler.CreateAuther)       // POST       /api/authors
	authorGroup.PATCH("/:id", handler.UpdateAuther)  // PATCH      /api/authors/:id
	authorGroup.DELETE("/:id", handler.DeleteAuther) // DELETE     /api/authors/:id

	//  API-Translators //
	translatorGroup := apiGroup.Group("/translators") // Base path  /api/translators
	translatorGroup.Use(middlewares.AuthMiddleware())
	translatorGroup.GET("", handler.ListTranslators)         // GET        /api/translators
	translatorGroup.GET("/:id", handler.OneTranslator)       // GET        /api/translators/:id
	translatorGroup.POST("", handler.CreateTranslator)       // POST       /api/translators
	translatorGroup.PATCH("/:id", handler.UpdateTranslator)  // PATCH      /api/translators/:id
	translatorGroup.DELETE("/:id", handler.UpdateTranslator) // DELETE     /api/translators/:id

	//  API-Publishers //
	publisherGroup := apiGroup.Group("/publishers") // Base path  /api/publishers
	publisherGroup.Use(middlewares.AuthMiddleware())
	publisherGroup.GET("", handler.ListPublishers)         // GET        /api/publishers
	publisherGroup.GET("/:id", handler.OnePublisher)       // GET        /api/publishers/:id
	publisherGroup.POST("", handler.CreatePublisher)       // POST       /api/publishers
	publisherGroup.PATCH("/:id", handler.UpdatePublisher)  // PATCH      /api/publishers/:id
	publisherGroup.DELETE("/:id", handler.DeletePublisher) // DELETE     /api/publishers/:id

	//  API-Conteries //
	countryGroup := apiGroup.Group("/countries") // Base path  /api/countries
	countryGroup.Use(middlewares.AuthMiddleware())
	countryGroup.GET("", handler.ListCountries)        // GET        /api/countries
	countryGroup.GET("/:id", handler.OneCountry)       // GET        /api/countries/:id
	countryGroup.POST("", handler.CreateCountry)       // POST       /api/countries
	countryGroup.PATCH("/:id", handler.UpdateCountry)  // PATCH      /api/countries/:id
	countryGroup.DELETE("/:id", handler.DeleteCountry) // DELETE     /api/countries/:id

	return router
}
