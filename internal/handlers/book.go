package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func AllBooks(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func OneBook(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func CreateBook(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func UpdateBook(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func DeleteBook(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}
