package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Me(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}
