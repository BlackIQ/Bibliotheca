package router

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.Use(cors.Default())

	// Root //
	router.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })       // GET  /
	router.GET("/health", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // GET  /health
	router.GET("/ping", func(ctx *gin.Context) { ctx.String(http.StatusOK, "pong") })  // GET  /ping

	// API //
	apiGroup := router.Group("/api") // Base path  /api

	// Auth //
	authGroup := apiGroup.Group("/auth")                                                   // Base path  /api/auth
	authGroup.POST("/signup", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // POST       /api/auth/signup
	authGroup.POST("/signin", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // POST       /api/auth/signin

	// User //
	userGroup := apiGroup.Group("/users")                                              // Base path  /api/users
	userGroup.POST("/me", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // GET       /api/users/me

	// API-Books //
	bookGroup := apiGroup.Group("/books")                                                 // Base path: /api/books
	bookGroup.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })       // GET        /api/books
	bookGroup.GET("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })    // GET        /api/books/:id
	bookGroup.POST("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })      // POST       /api/books
	bookGroup.PATCH("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })  // PATCH      /api/books/:id
	bookGroup.DELETE("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // DELETE     /api/books/:id

	//  API-Authors //
	authorGroup := apiGroup.Group("/authors")                                               // Base path  /api/authors
	authorGroup.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })       // GET        /api/authors
	authorGroup.GET("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })    // GET        /api/authors/:id
	authorGroup.POST("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })      // POST       /api/authors
	authorGroup.PATCH("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })  // PATCH      /api/authors/:id
	authorGroup.DELETE("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // DELETE     /api/authors/:id

	//  API-Translators //
	translatorGroup := apiGroup.Group("/translators")                                           // Base path  /api/translators
	translatorGroup.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })       // GET        /api/translators
	translatorGroup.GET("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })    // GET        /api/translators/:id
	translatorGroup.POST("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })      // POST       /api/translators
	translatorGroup.PATCH("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })  // PATCH      /api/translators/:id
	translatorGroup.DELETE("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // DELETE     /api/translators/:id

	//  API-Publishers //
	publisherGroup := apiGroup.Group("/publishers")                                            // Base path  /api/publishers
	publisherGroup.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })       // GET        /api/publishers
	publisherGroup.GET("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })    // GET        /api/publishers/:id
	publisherGroup.POST("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })      // POST       /api/publishers
	publisherGroup.PATCH("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })  // PATCH      /api/publishers/:id
	publisherGroup.DELETE("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // DELETE     /api/publishers/:id

	//  API-Conteries //
	countryGroup := apiGroup.Group("/countries")                                             // Base path  /api/countries
	countryGroup.GET("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })       // GET        /api/countries
	countryGroup.GET("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })    // GET        /api/countries/:id
	countryGroup.POST("/", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })      // POST       /api/countries
	countryGroup.PATCH("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })  // PATCH      /api/countries/:id
	countryGroup.DELETE("/:id", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) }) // DELETE     /api/countries/:id

	return router
}
