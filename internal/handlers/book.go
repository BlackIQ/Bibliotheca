package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/BlackIQ/Bibliotheca/internal/services"
)

type BookHandler struct {
	Service *services.BookService
}

func NewBookHandler(service *services.BookService) *BookHandler {
	return &BookHandler{
		Service: service,
	}
}

func (h *BookHandler) AllBooks(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func (h *BookHandler) OneBook(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func (h *BookHandler) CreateBook(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func (h *BookHandler) UpdateBook(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func (h *BookHandler) DeleteBook(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}
