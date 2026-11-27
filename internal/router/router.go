package router

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/BlackIQ/Bibliotheca/internal/handlers"
	"github.com/BlackIQ/Bibliotheca/internal/middlewares"
	"github.com/BlackIQ/Bibliotheca/internal/repositories"
	"github.com/BlackIQ/Bibliotheca/internal/services"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	router := gin.Default()

	router.Use(cors.Default())

	// Root //
	router.GET("/", func(ctx *gin.Context) { ctx.JSON(http.StatusOK, gin.H{"a": "b"}) }) // GET  /
	router.GET("/health", func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })   // GET  /health
	router.GET("/ping", func(ctx *gin.Context) { ctx.String(http.StatusOK, "pong") })    // GET  /ping

	// API //
	apiGroup := router.Group("/api") // Base path  /api

	// API Auth //
	// authGroup := apiGroup.Group("/auth")      // Base path  /api/auth
	// authGroup.POST("/signup", handler.Signup) // POST       /api/auth/signup
	// authGroup.POST("/signin", handler.Signin) // POST       /api/auth/signin

	// API Users //
	userRepository := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepository)
	userHandler := handlers.NewUserHandler(userService)

	userGroup := apiGroup.Group("/users") // Base path  /api/users
	userGroup.Use(middlewares.AuthMiddleware())

	userGroup.GET("/me", userHandler.Me) // GET        /api/users/me

	// API Books //
	bookGroup := apiGroup.Group("/books") // Base path: /api/books
	bookGroup.Use(middlewares.AuthMiddleware())
	// bookGroup.GET("", handler.AllBooks)          // GET        /api/books
	// bookGroup.GET("/:id", handler.OneBook)       // GET        /api/books/:id
	// bookGroup.POST("", handler.CreateBook)       // POST       /api/books
	// bookGroup.PATCH("/:id", handler.UpdateBook)  // PATCH      /api/books/:id
	// bookGroup.DELETE("/:id", handler.DeleteBook) // DELETE     /api/books/:id

	// API Authors //
	authorRepository := repositories.NewAuthorRepository(db)
	authorService := services.NewAuthorService(authorRepository)
	authorHandler := handlers.NewAuthorHandler(authorService)

	authorGroup := apiGroup.Group("/authors") // Base path  /api/authors
	authorGroup.Use(middlewares.AuthMiddleware())

	authorGroup.GET("", authorHandler.All)           // GET        /api/authors
	authorGroup.GET("/:id", authorHandler.One)       // GET        /api/authors/:id
	authorGroup.POST("", authorHandler.Create)       // POST       /api/authors
	authorGroup.PATCH("/:id", authorHandler.Update)  // PATCH      /api/authors/:id
	authorGroup.DELETE("/:id", authorHandler.Delete) // DELETE     /api/authors/:id

	// API Translators //
	translatorRepository := repositories.NewTranslatorRepository(db)
	translatorService := services.NewTranslatorService(translatorRepository)
	translatorHandler := handlers.NewTranslatorHandler(translatorService)

	translatorGroup := apiGroup.Group("/translators") // Base path  /api/translators
	translatorGroup.Use(middlewares.AuthMiddleware())

	translatorGroup.GET("", translatorHandler.All)           // GET        /api/translators
	translatorGroup.GET("/:id", translatorHandler.One)       // GET        /api/translators/:id
	translatorGroup.POST("", translatorHandler.Create)       // POST       /api/translators
	translatorGroup.PATCH("/:id", translatorHandler.Update)  // PATCH      /api/translators/:id
	translatorGroup.DELETE("/:id", translatorHandler.Delete) // DELETE     /api/translators/:id

	// API Publishers //
	publisherRepository := repositories.NewPublisherRepository(db)
	publisherService := services.NewPublisherService(publisherRepository)
	publisherHandler := handlers.NewPublisherHandler(publisherService)

	publisherGroup := apiGroup.Group("/publishers") // Base path  /api/publishers
	publisherGroup.Use(middlewares.AuthMiddleware())

	publisherGroup.GET("", publisherHandler.All)           // GET        /api/publishers
	publisherGroup.GET("/:id", publisherHandler.One)       // GET        /api/publishers/:id
	publisherGroup.POST("", publisherHandler.Create)       // POST       /api/publishers
	publisherGroup.PATCH("/:id", publisherHandler.Update)  // PATCH      /api/publishers/:id
	publisherGroup.DELETE("/:id", publisherHandler.Delete) // DELETE     /api/publishers/:id

	// API Conteries //
	countryRepository := repositories.NewCountryRepository(db)
	countryService := services.NewCountryService(countryRepository)
	countryHandler := handlers.NewCountryHandler(countryService)

	countryGroup := apiGroup.Group("/countries") // Base path  /api/countries
	countryGroup.Use(middlewares.AuthMiddleware())

	countryGroup.GET("", countryHandler.All)           // GET        /api/countries
	countryGroup.GET("/:id", countryHandler.One)       // GET        /api/countries/:id
	countryGroup.POST("", countryHandler.Create)       // POST       /api/countries
	countryGroup.PATCH("/:id", countryHandler.Update)  // PATCH      /api/countries/:id
	countryGroup.DELETE("/:id", countryHandler.Delete) // DELETE     /api/countries/:id

	return router
}
