package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ListPublishers(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func OnePublisher(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func CreatePublisher(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func UpdatePublisher(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func DeletePublisher(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}
