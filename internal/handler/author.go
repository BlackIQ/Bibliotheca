package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ListAuthers(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func OneAuther(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func CreateAuther(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func UpdateAuther(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func DeleteAuther(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}
