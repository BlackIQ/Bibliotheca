package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ListTranslators(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func OneTranslator(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func CreateTranslator(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func UpdateTranslator(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func DeleteTranslator(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}
